package transport

import (
	"bufio"
	"context"
	"errors"
	"net"
	"lightkeeper/internal/model"
	"lightkeeper/internal/service"
	"sync"
	"time"
)

type server struct {
	mu        sync.Mutex
	engine    *service.Engine
	subs      map[chan model.Snapshot]bool
	wake      chan struct{}
	demand    time.Time
	idleSince time.Time
}

func (s *server) publish() {
	for ch := range s.subs {
		select {
		case <-ch:
		default:
		}
		ch <- s.engine.Snapshot
	}
}
func (s *server) touch() {
	s.idleSince = time.Now()
	select {
	case s.wake <- struct{}{}:
	default:
	}
}

func (s *server) dispatch(ctx context.Context, q model.Request) (any, *model.Fault, chan model.Snapshot) {
	s.mu.Lock()
	defer s.mu.Unlock()
	eng := s.engine
	defer s.touch()
	if ctx.Err() != nil {
		return nil, model.Err("unavailable", "Request expired"), nil
	}
	before := eng.Snapshot.Sequence
	defer func() {
		if eng.Snapshot.Sequence != before {
			s.publish()
		}
	}()
	switch q.Op {
	case "list", "inspect", "subscribe":
		if q.Op != "subscribe" {
			s.demand = time.Now().Add(5 * time.Second)
		}
		if age := time.Since(eng.Snapshot.At); age >= 2*time.Second || age < 0 {
			eng.Reconcile(ctx)
		}
		snap := eng.Snapshot
		if snap.Schema != 1 {
			return nil, model.Err("unavailable", "Discovery failed"), nil
		}
		switch q.Op {
		case "inspect":
			if t, ok := snap.Find(q.Target); ok {
				return t, nil, nil
			}
			return nil, model.Err("not_found", "No listener"), nil
		case "subscribe":
			if before != snap.Sequence {
				s.publish()
				before = snap.Sequence
			}
			ch := make(chan model.Snapshot, 1)
			s.subs[ch] = q.Visible != nil && *q.Visible
			return snap, nil, ch
		}
		return snap, nil, nil
	default:
		result, f := eng.Apply(ctx, q)
		if f != nil {
			return nil, f, nil
		}
		return result, nil, nil
	}
}
func (s *server) handle(ctx context.Context, c *net.UnixConn) {
	defer c.Close()
	if !peer(c) {
		return
	}
	reader := bufio.NewReader(c)
	for {
		c.SetReadDeadline(time.Now().Add(8 * time.Second))
		line, e := frame(reader)
		if e != nil {
			return
		}
		q, f := decode(line)
		var result any
		var sub chan model.Snapshot
		if f == nil {
			request, cancel := context.WithTimeout(ctx, 7*time.Second)
			result, f, sub = s.dispatch(request, q)
			cancel()
		}
		if sub != nil {
			defer func() {
				s.mu.Lock()
				delete(s.subs, sub)
				s.touch()
				s.mu.Unlock()
			}()
		}
		if send(c, response{V: 1, ID: model.Clean(q.ID), OK: f == nil, Result: result, Error: f}) != nil {
			return
		}
		if sub == nil {
			continue
		}
		c.SetReadDeadline(time.Time{})
		disconnected := make(chan struct{})
		go func() { reader.ReadByte(); close(disconnected) }()
		for {
			select {
			case <-ctx.Done():
				return
			case <-disconnected:
				return
			case snap := <-sub:
				if send(c, response{V: 1, OK: true, Event: "snapshot", Result: snap}) != nil {
					return
				}
			}
		}
	}
}
func (s *server) period() time.Duration {
	if time.Now().Before(s.demand) {
		return 2 * time.Second
	}
	for _, visible := range s.subs {
		if visible {
			return 2 * time.Second
		}
	}
	if len(s.subs) > 0 {
		return 20 * time.Second
	}
	return 30 * time.Second
}
func (s *server) loop(ctx context.Context, cancel context.CancelFunc, idleTimeout time.Duration) {
	timer := time.NewTimer(0)
	defer timer.Stop()
	var retry time.Time
	for {
		select {
		case <-ctx.Done():
			return
		case <-s.wake:
		case <-timer.C:
		}
		s.mu.Lock()
		e := s.engine
		age := time.Since(e.Snapshot.At)
		period := s.period()
		// Recompute from absolute time after each wake, including clock jumps.
		if (age >= period || age < 0 || e.Delay(period) <= 10*time.Millisecond) && !time.Now().Before(retry) {
			if e.Reconcile(ctx) != nil {
				retry = time.Now().Add(2 * time.Second)
			} else {
				retry = time.Time{}
			}
			s.publish()
		}
		delay := e.Delay(max(10*time.Millisecond, period-time.Since(e.Snapshot.At)))
		if e.Scheduled() {
			delay = min(delay, time.Second)
		}
		delay = max(delay, time.Until(retry))
		if idleTimeout > 0 {
			if len(s.subs) > 0 || e.HasWork() {
				s.idleSince = time.Time{}
			} else {
				if s.idleSince.IsZero() {
					s.idleSince = time.Now()
				}
				remaining := idleTimeout - time.Since(s.idleSince)
				if remaining <= 0 {
					// Serialize shutdown with dispatch so no new work can commit.
					cancel()
					s.mu.Unlock()
					return
				}
				delay = min(delay, remaining)
			}
		}
		s.mu.Unlock()
		timer.Reset(delay)
	}
}

// An idleTimeout of zero keeps foreground and launchd services running.
func Serve(ctx context.Context, l *Listener, e *service.Engine, idleTimeout time.Duration) error {
	ctx, cancel := context.WithCancel(ctx)
	s := server{engine: e, subs: map[chan model.Snapshot]bool{}, wake: make(chan struct{}, 1)}
	var wg sync.WaitGroup
	defer func() { cancel(); wg.Wait() }()
	wg.Go(func() { <-ctx.Done(); l.UnixListener.Close() })
	wg.Go(func() { s.loop(ctx, cancel, idleTimeout) })
	slots := make(chan struct{}, 32)
	for {
		c, err := l.AcceptUnix()
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				return nil
			}
			return err
		}
		select {
		case slots <- struct{}{}:
			wg.Go(func() {
				defer func() { <-slots }()
				stop := context.AfterFunc(ctx, func() { c.Close() })
				defer stop()
				s.handle(ctx, c)
			})
		default:
			c.Close()
		}
	}
}

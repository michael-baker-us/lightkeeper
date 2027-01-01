// Package service serializes discovery, validation, durable changes and delivery.
// Engine methods are called by one writer. Published snapshots are immutable.
package service

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"maps"
	"slices"
	"strings"
	"time"

	"lightkeeper/internal/model"
)

type Record struct {
	Fingerprint string
	Endpoints   []model.Endpoint
	Generation  int64
	Zone        string
	Seconds     int
	Schedule    model.Schedule
	Firing      bool
}
type Records map[string]Record
type Store interface{ Save(Records) error }
type Engine struct {
	Now         func() time.Time
	Scan        func(context.Context) (model.Snapshot, error)
	Signal      func(model.Target) error
	Alive       func(model.Target) bool
	Store       Store
	Snapshot    model.Snapshot
	active      Records
	serial      int64
	notice      string
	noticeUntil time.Time
	pending     map[string]observation
}
type observation struct {
	target   model.Target
	progress model.StopProgress
}

func New(store Store, records Records) *Engine {
	var seed [8]byte
	rand.Read(seed[:])
	if records == nil {
		records = Records{}
	}
	return &Engine{Now: time.Now, Store: store, active: records, serial: int64(binary.LittleEndian.Uint64(seed[:]) & ((1 << 51) - 1)), pending: map[string]observation{}}
}
func (e *Engine) next() int64 { e.serial++; return e.serial }
func same(a, b model.Target) bool {
	return a.ID == b.ID && a.Fingerprint == b.Fingerprint && model.Value(a.Protected) == model.Value(b.Protected) && slices.Equal(a.Endpoints, b.Endpoints)
}
func matches(t model.Target, r Record) bool {
	return t.PID > 1 && t.Started != nil && t.Protected == nil && t.Fingerprint != "" && t.Fingerprint == r.Fingerprint && len(t.Endpoints) > 0 && slices.Equal(t.Endpoints, r.Endpoints)
}

// A status lasts until the underlying condition changes. One-off feedback
// expires once, even when subscribers repeatedly receive the same snapshot.
func (e *Engine) setStatus(text string) {
	e.notice = text
	e.noticeUntil = time.Time{}
}

func (e *Engine) feedback(text string) {
	e.notice = text
	e.noticeUntil = e.Now().Add(6 * time.Second)
}

func (e *Engine) commit(records Records) *model.Fault {
	if err := e.Store.Save(records); err != nil {
		e.setStatus("Schedule storage failed · check permissions and disk space")
		return model.Err("persistence_failed", e.notice)
	}
	e.active = records
	if e.notice == "Schedule storage failed · check permissions and disk space" {
		e.setStatus("")
	}
	return nil
}
func (e *Engine) publish(s model.Snapshot) {
	s.Sequence = e.Snapshot.Sequence + 1
	if !e.noticeUntil.IsZero() && !e.Now().Before(e.noticeUntil) {
		e.setStatus("")
	}
	// Publish a fresh list so a concurrent subscriber keeps its original view.
	s.Stopping = nil
	for id, p := range e.pending {
		// A process can keep shutting down after its last listener closes.
		// Only advertise progress for ports still present in this scan.
		if target, listening := s.Find(id); listening {
			progress := p.progress
			progress.Scope = target.Scope()
			s.Stopping = append(s.Stopping, progress)
		}
	}
	slices.SortFunc(s.Stopping, func(a, b model.StopProgress) int {
		if order := b.StartedAt.Compare(a.StartedAt); order != 0 {
			return order
		}
		return strings.Compare(a.Target, b.Target)
	})
	s.Notice = e.notice
	e.Snapshot = s
}
func (e *Engine) update(id string, schedule model.Schedule, revision int64) {
	s := e.Snapshot
	s.Targets = slices.Clone(s.Targets)
	for i, t := range s.Targets {
		if t.ID == id {
			s.Targets[i].Schedule = schedule
			s.Targets[i].Revision = revision
		}
	}
	e.publish(s)
}
func (e *Engine) Refresh(ctx context.Context) *model.Fault {
	s, err := e.Scan(ctx)
	if err != nil || s.Partial || s.Source != "live" {
		if err != nil || e.Snapshot.Schema != 0 {
			s = e.Snapshot
		}
		s.Partial = true
		e.setStatus("Scan incomplete · actions paused")
		e.publish(s)
		return model.Err("unavailable", e.notice)
	}
	if e.notice == "Scan incomplete · actions paused" {
		e.setStatus("")
	}
	s.Targets = slices.Clone(s.Targets)
	var cleaned Records
	for id, r := range e.active {
		t, ok := s.Find(id)
		if r.Firing || !ok || !matches(t, r) {
			if cleaned == nil {
				cleaned = maps.Clone(e.active)
			}
			delete(cleaned, id)
			if r.Firing {
				e.setStatus("Previous stop outcome unknown · will not retry")
			} else if !ok {
				e.feedback("Listener gone · schedule cleared")
			} else {
				e.feedback(t.Owner + " changed · schedule cancelled")
			}
		}
	}
	if cleaned != nil {
		if f := e.commit(cleaned); f != nil {
			s.Partial = true
			e.publish(s)
			return f
		}
	}
	for i := range s.Targets {
		t := &s.Targets[i]
		t.Endpoints = slices.Clone(t.Endpoints)
		old, ok := e.Snapshot.Find(t.ID)
		if !ok || !same(old, *t) || e.Snapshot.Partial {
			t.Revision = e.next()
		} else {
			t.Revision = old.Revision
		}
		t.Schedule = model.Schedule{Mode: "none"}
		if r, ok := e.active[t.ID]; ok {
			t.Schedule = r.Schedule
		}
	}
	for id, p := range e.pending {
		_, listening := s.Find(id)
		beforeDeadline := e.Now().Before(p.progress.CheckAt)
		switch {
		case listening && beforeDeadline:
			continue
		case listening:
			e.feedback(p.target.Owner + " still running and listening after 5s")
		case e.Alive == nil:
			e.feedback(p.target.Owner + " no longer listening")
		case !e.Alive(p.target):
			e.feedback(p.target.Owner + " exited · listener closed")
		case beforeDeadline:
			// Report closure once and allow the process to finish gracefully.
			if _, wasListening := e.Snapshot.Find(id); wasListening {
				e.feedback(p.target.Owner + " · listener closed")
			}
			continue
		default:
			e.feedback(p.target.Owner + " still running · listener closed")
		}
		delete(e.pending, id)
	}
	e.publish(s)
	return nil
}
func stale() *model.Fault {
	return model.Err("stale_target", "Target or schedule changed. Review before trying again.")
}
func (e *Engine) Apply(ctx context.Context, q model.Request) (model.Result, *model.Fault) {
	var zero model.Result
	if q.Target == "" || q.Revision <= 0 {
		return zero, model.Err("invalid_request", "Target and revision required")
	}
	if f := e.Refresh(ctx); f != nil {
		return zero, f
	}
	t, ok := e.Snapshot.Find(q.Target)
	if !ok {
		return zero, model.Err("not_found", "Listener no longer present")
	}
	if t.Protected != nil {
		return zero, model.Err("protected", "Protected · "+*t.Protected)
	}
	if t.Revision != q.Revision || t.Fingerprint == "" || t.PID <= 1 || t.Started == nil {
		return zero, stale()
	}
	if _, busy := e.pending[t.ID]; busy {
		return zero, stale()
	}
	plan, f := q.Plan(e.Now(), e.Snapshot.Zone)
	if f != nil {
		return zero, f
	}
	if err := ctx.Err(); err != nil {
		return zero, model.Err("unavailable", "Request expired")
	}
	revision := e.next()
	record := Record{Fingerprint: t.Fingerprint, Endpoints: slices.Clone(t.Endpoints), Generation: revision, Zone: e.Snapshot.Zone, Schedule: plan, Seconds: q.Seconds}
	res := model.Result{Revision: revision, Schedule: plan}
	if q.Op == "stop" {
		if f := e.deliver(ctx, t, record); f != nil {
			return zero, f
		}
		res.Status = "stopping"
		return res, nil
	}
	next := maps.Clone(e.active)
	if q.Op == "release" {
		delete(next, t.ID)
	} else {
		next[t.ID] = record
	}
	if f := e.commit(next); f != nil {
		return zero, f
	}
	e.update(t.ID, plan, revision)
	return res, nil
}

// An in-flight marker must reach disk before delivery. Recovery never replays it.
func (e *Engine) deliver(ctx context.Context, t model.Target, r Record) *model.Fault {
	next := maps.Clone(e.active)
	r.Firing = true
	next[t.ID] = r
	if f := e.commit(next); f != nil {
		return f
	}
	fresh, err := e.Scan(ctx)
	check, ok := fresh.Find(t.ID)
	var failure *model.Fault
	if err != nil || ctx.Err() != nil || fresh.Partial || fresh.Source != "live" || !ok || !same(t, check) || !matches(check, r) || e.active[t.ID].Generation != r.Generation {
		failure = stale()
		e.feedback(t.Owner + " stop refused · identity or listeners changed")
	} else if err = e.Signal(check); err != nil {
		failure = model.Err("stop_failed", "Graceful stop failed")
		e.feedback(t.Owner + " stop failed")
	} else {
		e.setStatus("")
		e.pending[t.ID] = observation{t, t.StopProgress(e.Now())}
	}
	next = maps.Clone(next)
	delete(next, t.ID)
	if f := e.commit(next); f != nil {
		e.setStatus("Stop outcome uncertain · check listener before retrying")
		failure = model.Err("persistence_failed", e.notice)
	}
	e.update(t.ID, model.Schedule{Mode: "none"}, r.Generation)
	return failure
}
func (e *Engine) Reconcile(ctx context.Context) *model.Fault {
	if f := e.Refresh(ctx); f != nil {
		return f
	}
	for id, r := range e.active {
		d := r.Schedule.Deadline
		if r.Firing || d == nil || e.Now().Before(*d) {
			continue
		}
		t, ok := e.Snapshot.Find(id)
		if !ok || !matches(t, r) || e.active[id].Generation != r.Generation {
			continue
		}
		r.Generation = e.next()
		if f := e.deliver(ctx, t, r); f != nil {
			return f
		}
	}
	return nil
}
func (e *Engine) Delay(maximum time.Duration) time.Duration {
	now := e.Now().UTC()
	d := maximum
	if !e.noticeUntil.IsZero() {
		d = min(d, e.noticeUntil.Sub(now))
	}
	for _, r := range e.active {
		if end := r.Schedule.Deadline; end != nil {
			d = min(d, end.Sub(now))
		}
	}
	for _, p := range e.pending {
		d = min(d, p.progress.CheckAt.Sub(now))
	}
	if e.Snapshot.Partial || e.notice == "Schedule storage failed · check permissions and disk space" {
		return max(d, 2*time.Second)
	}
	return max(d, 10*time.Millisecond)
}

func (e *Engine) Scheduled() bool { return len(e.active) > 0 }

func (e *Engine) HasWork() bool { return e.Scheduled() || len(e.pending) > 0 }

package main

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"lightkeeper/internal/discovery"
	"lightkeeper/internal/model"
	"lightkeeper/internal/service"
	"lightkeeper/internal/transport"
)

// liveList can retry discovery, never a change. The daemon's existing socket
// lock elects one writer if several dashboards start at the same time.
func liveList(ctx context.Context) (model.Snapshot, *model.Fault) {
	s, fault := list()
	if fault != transport.Offline || ctx.Err() != nil {
		return s, fault
	}
	exe, err := os.Executable()
	if err != nil {
		return s, model.Err("unavailable", "Cannot locate Lightkeeper executable")
	}
	cmd := exec.Command(exe, "daemon", "--on-demand")
	cmd.Dir = "/"
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	var diagnostics bytes.Buffer
	cmd.Stderr = &diagnostics
	if err := cmd.Start(); err != nil {
		return s, model.Err("unavailable", "Cannot start Lightkeeper service")
	}
	exited := make(chan string, 1)
	go func() {
		cmd.Wait()
		exited <- strings.TrimPrefix(strings.TrimSpace(diagnostics.String()), "lightkeeper: ")
	}()

	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	poll := time.NewTicker(30 * time.Millisecond)
	defer poll.Stop()
	for {
		select {
		case <-ctx.Done():
			return s, model.Err("unavailable", "Service did not start in time")
		case message := <-exited:
			// Another process may have won the lock before binding its socket.
			if message != "" {
				return s, model.Err("unavailable", message)
			}
		case <-poll.C:
			if s, fault = list(); fault != transport.Offline {
				return s, fault
			}
		}
	}
}

func daemon(idleTimeout time.Duration) int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer stop()
	dir := transport.Home()
	l, err := transport.Listen(dir)
	if err == transport.ErrLocked && idleTimeout > 0 {
		return 0 // A concurrent start already owns this service directory.
	}
	if err != nil {
		return fail(1, err.Error())
	}
	defer l.Close()
	disk := service.Disk(dir)
	r, err := disk.Load()
	if err != nil {
		return fail(1, err.Error())
	}
	e := service.New(disk, r)
	e.Scan = discovery.Scan
	e.Signal = discovery.Terminate
	e.Alive = func(t model.Target) bool { return discovery.SameProcess(t.PID, *t.Started) }
	if err = transport.Serve(ctx, l, e, idleTimeout); err != nil {
		return fail(1, err.Error())
	}
	return 0
}

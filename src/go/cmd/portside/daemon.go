package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"portside/internal/discovery"
	"portside/internal/model"
	"portside/internal/service"
	"portside/internal/transport"
)

func daemon() int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer stop()
	dir := transport.Home()
	l, err := transport.Listen(dir)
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
	if err = transport.Serve(ctx, l, e); err != nil {
		return fail(1, err.Error())
	}
	return 0
}

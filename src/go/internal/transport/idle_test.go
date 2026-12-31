package transport

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"testing"
	"time"

	"lightkeeper/internal/model"
	"lightkeeper/internal/service"
)

func TestSubscriberKeepsOnDemandServiceAlive(t *testing.T) {
	dir, err := os.MkdirTemp("/tmp", "ps-idle-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	listener, err := Listen(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	engine := service.New(nil, nil)
	engine.Scan = func(context.Context) (model.Snapshot, error) {
		return model.Snapshot{Schema: 1, Source: "live", At: time.Now()}, nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	const idle = 250 * time.Millisecond
	go func() {
		defer close(done)
		if err := Serve(ctx, listener, engine, idle); err != nil {
			t.Error(err)
		}
	}()
	defer func() { cancel(); <-done }()
	c, err := net.Dial("unix", SocketPath(dir))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(2 * time.Second))
	fmt.Fprintln(c, `{"v":1,"op":"subscribe","id":"app","visible":false}`)
	var reply response
	if err := json.NewDecoder(c).Decode(&reply); err != nil || !reply.OK {
		t.Fatalf("subscribe: %v %v", reply, err)
	}
	select {
	case <-done:
		t.Fatal("exited while the menu was subscribed")
	case <-time.After(2 * idle):
	}
	c.Close()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("did not exit after the last subscriber disconnected")
	}
}

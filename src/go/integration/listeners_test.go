package integration

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"lightkeeper/internal/discovery"
	"lightkeeper/internal/model"
	"lightkeeper/internal/service"
	"lightkeeper/internal/transport"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestOwnedListener(t *testing.T) {
	dir, err := os.MkdirTemp("/tmp", "ps-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	sock := filepath.Join(dir, "portside.sock")
	stale, err := net.ListenUnix("unix", &net.UnixAddr{Name: sock, Net: "unix"})
	if err != nil {
		t.Fatal(err)
	}
	stale.SetUnlinkOnClose(false)
	stale.Close()
	os.Chmod(sock, 0600)
	l, err := transport.Listen(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	if _, err := transport.Listen(dir); err == nil {
		t.Fatal("second writer")
	}
	if err = os.WriteFile(filepath.Join(dir, "server.js"), []byte(`const net=require("net");
for(let i=0;i<2;i++){let s=net.createServer().listen(0,'127.0.0.1',()=>console.log(s.address().port))}`), 0600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("node", "server.js")
	cmd.Dir = dir
	out, _ := cmd.StdoutPipe()
	if err = cmd.Start(); err != nil {
		t.Fatal(err)
	}
	exited := make(chan error, 1)
	go func() { exited <- cmd.Wait() }()
	defer func() { cmd.Process.Kill() }()
	ports := bufio.NewReader(out)
	p, _ := ports.ReadString('\n')
	ports.ReadString('\n')
	port, _ := strconv.Atoi(strings.TrimSpace(p))
	s, err := discovery.Scan(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	original, f := s.Resolve(port, "")
	if f != nil || original.PID != cmd.Process.Pid || original.Protected != nil || len(original.Ports()) != 2 {
		t.Fatalf("fixture unavailable %v %v", f, model.Value(original.Protected))
	}
	engine := service.New(service.Disk(dir), nil)
	engine.Scan = discovery.Scan
	engine.Signal = func(t model.Target) error {
		if t.ID != original.ID || t.PID != cmd.Process.Pid || t.Fingerprint != original.Fingerprint {
			return fmt.Errorf("unexpected target")
		}
		return discovery.Terminate(t)
	}
	ctx, cancel := context.WithCancel(context.Background())
	finished := make(chan error, 1)
	go func() { finished <- transport.Serve(ctx, l, engine, 15*time.Second) }()
	defer func() {
		cancel()
		if err := <-finished; err != nil {
			t.Error(err)
		}
	}()
	c, err := net.Dial("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(4 * time.Second))
	fmt.Fprint(c, `{"v":1,"id":"a",`)
	fmt.Fprintln(c, `"op":"list"}`+"\n"+`{"v":1,"id":"b","op":"subscribe"}`)
	dec := json.NewDecoder(c)
	for _, id := range []string{"a", "b"} {
		var r struct {
			ID     string
			Result model.Snapshot
		}
		if dec.Decode(&r) != nil || r.ID != id {
			t.Fatal("framing")
		}
		s = r.Result
	}
	if os.Getenv("LIGHTKEEPER_CROSS") == "1" {
		c.Close()
		root, err := filepath.Abs("../../..")
		if err != nil {
			t.Fatal(err)
		}
		cli := filepath.Join(root, "build", "lightkeeper")
		run := func(binary string, args ...string) string {
			command := exec.Command(binary, args...)
			command.Dir = root
			command.Env = append(os.Environ(), "LIGHTKEEPER_HOME="+dir, "LIGHTKEEPER_TEST_SOCKET=1", "LIGHTKEEPER_TEST_CHILD="+original.ID)
			b, err := command.CombinedOutput()
			if err != nil {
				t.Fatalf("%s %v: %v %s", binary, args, err, b)
			}
			return string(b)
		}
		run("swift", "test", "--package-path", "src/macos", "--filter", "testService")
		if !strings.Contains(run(cli, "inspect", strconv.Itoa(port)), "lease ·") {
			t.Fatal("Swift lease not visible")
		}
		t.Log("Swift lease visible to CLI")
		run("python3", "tests/integration/check_client.py", strconv.Itoa(port))
		if !strings.Contains(run(cli, "inspect", strconv.Itoa(port)), "curfew ·") {
			t.Fatal("TUI curfew not visible")
		}
		t.Log(run(cli, "release", strconv.Itoa(port), "--target", original.ID))
		t.Log(run(cli, "lease", strconv.Itoa(port), "1m", "--yes", "--target", original.ID))
		select {
		case <-exited:
			if cmd.ProcessState.String() != "signal: terminated" {
				t.Fatal(cmd.ProcessState)
			}
		case <-time.After(68 * time.Second):
			t.Fatal("deadline missed")
		}
		return
	}
	current, _ := s.Find(original.ID)
	q := model.Request{V: 1, ID: "test", Op: "lease", Target: original.ID, Revision: current.Revision, Seconds: 60}
	var result model.Result
	if f = transport.Call(dir, q, &result); f != nil {
		t.Fatal(f)
	}
	if f = transport.Call(dir, q, &result); f == nil || f.Code != "stale_target" {
		t.Fatal("duplicate accepted", f)
	}
	q.Revision = result.Revision
	q.Seconds = 0
	q.Op = "release"
	if f = transport.Call(dir, q, &result); f != nil {
		t.Fatal(f)
	}
	q.Revision = result.Revision
	q.Op = "stop"
	if f = transport.Call(dir, q, &result); f != nil {
		t.Fatal(f)
	}
	select {
	case <-exited:
		if cmd.ProcessState.String() != "signal: terminated" {
			t.Fatal(cmd.ProcessState)
		}
	case <-time.After(4 * time.Second):
		t.Fatal("did not exit")
	}
}

// Exercise genuine numeric port reuse. Neither child receives a lifecycle
// signal from this test. Closing its private stdin tells it to exit naturally.
func TestPortReuse(t *testing.T) {
	dir := t.TempDir()
	const script = `const net=require("net")
const s=net.createServer().listen(Number(process.argv[2]),'127.0.0.1',()=>console.log(s.address().port))
process.stdin.on('end',()=>s.close()).resume()`
	if e := os.WriteFile(filepath.Join(dir, "server.js"), []byte(script), 0600); e != nil {
		t.Fatal(e)
	}
	start := func(p int) (int, int, func()) {
		c := exec.Command("node", "server.js", strconv.Itoa(p))
		c.Dir = dir
		out, _ := c.StdoutPipe()
		in, _ := c.StdinPipe()
		if err := c.Start(); err != nil {
			t.Fatal(err)
		}
		closed := false
		closeChild := func() {
			if !closed {
				closed = true
				in.Close()
				if err := c.Wait(); err != nil {
					t.Error(err)
				}
			}
		}
		t.Cleanup(closeChild)
		text, err := bufio.NewReader(out).ReadString('\n')
		if err != nil {
			t.Fatal(err)
		}
		port, err := strconv.Atoi(strings.TrimSpace(text))
		if err != nil {
			t.Fatal(err)
		}
		return port, c.Process.Pid, closeChild
	}
	port, pid, stop := start(0)
	ctx := context.Background()
	clock := time.Now()
	engine := service.New(service.Disk(dir), nil)
	engine.Scan = discovery.Scan
	engine.Now = func() time.Time { return clock }
	engine.Signal = func(model.Target) error { t.Fatal("attempted delivery to replacement"); return nil }
	if f := engine.Refresh(ctx); f != nil {
		t.Fatal(f)
	}
	original, f := engine.Snapshot.Resolve(port, "")
	if f != nil || original.PID != pid {
		t.Fatal("unexpected original")
	}
	req := model.Request{Op: "lease", Target: original.ID, Revision: original.Revision, Seconds: 60}
	if _, f = engine.Apply(ctx, req); f != nil {
		t.Fatal(f)
	}
	stop()
	_, other, _ := start(port)
	clock = clock.Add(2 * time.Minute)
	if f = engine.Reconcile(ctx); f != nil {
		t.Fatal(f)
	}
	fresh, f := engine.Snapshot.Resolve(port, "")
	if f != nil || fresh.PID != other || fresh.ID == original.ID || fresh.Schedule.Mode != "none" {
		t.Fatal("incorrect replacement")
	}
	if _, f = engine.Apply(ctx, req); f == nil || f.Code != "not_found" {
		t.Fatal("old request accepted")
	}
}

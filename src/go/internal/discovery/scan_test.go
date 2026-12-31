package discovery

import (
	"context"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	b := []byte("p88\x00c星 App\x00u501\x00\nf9\x00tIPv4\x00n*:7777\x00\nf10\x00tIPv6\x00n[::1]:7777\x00\nf11\x00tIPv6\x00n[::1]:7777\x00\n")
	a, bad := parse(b)
	if bad || len(a) != 1 || len(a[0].endpoints) != 2 || a[0].name != "星 App" {
		t.Fatal(a)
	}
	if _, bad = parse(b[:len(b)-3]); !bad {
		t.Fatal()
	}
}
func TestLive(t *testing.T) {
	for _, git := range []bool{false, true} {
		dir := t.TempDir()
		run := func(args ...string) {
			cmd := exec.Command("/usr/bin/git", args...)
			cmd.Dir = dir
			if e := cmd.Run(); e != nil {
				t.Fatal(e)
			}
		}
		if git {
			run("init", "-b", "first")
		}
		os.WriteFile(filepath.Join(dir, "listen.js"), []byte("const s=require('net').createServer().listen(0,'127.0.0.1',()=>console.log(s.address().port));process.stdin.on('end',()=>s.close()).resume()"), 0600)
		cmd := exec.Command("node", "listen.js")
		cmd.Dir = dir
		in, _ := cmd.StdinPipe()
		out, _ := cmd.StdoutPipe()
		if e := cmd.Start(); e != nil {
			t.Fatal(e)
		}
		defer func() { in.Close(); cmd.Wait() }()
		b := make([]byte, 32)
		n, _ := out.Read(b)
		port := strings.TrimSpace(string(b[:n]))
		for _, branch := range []string{"first", "second"} {
			if git {
				run("symbolic-ref", "HEAD", "refs/heads/"+branch)
			}
			s, e := Scan(context.Background())
			if e != nil || s.Partial {
				t.Fatal(e)
			}
			found := false
			for _, target := range s.Targets {
				if target.PID == cmd.Process.Pid {
					found = true
					if target.Addresses() != net.JoinHostPort("127.0.0.1", port) || target.Started == nil || target.RSS == nil || git && (target.Branch == nil || *target.Branch != branch) || !git && target.Root != nil {
						t.Fatalf("%+v", target)
					}
				}
			}
			if !found {
				t.Fatal("missing child")
			}
		}
	}
}

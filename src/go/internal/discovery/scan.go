package discovery

import (
	"bytes"
	"cmp"
	"context"
	"fmt"
	"net"
	"net/netip"
	"os/exec"
	"lightkeeper/internal/model"
	"slices"
	"strconv"
	"strings"
	"time"
)

type owner struct {
	pid, uid  int
	name      string
	endpoints []model.Endpoint
}

func parse(b []byte) ([]owner, bool) {
	var out []owner
	partial := false
	for _, line := range bytes.Split(b, []byte{'\n'}) {
		if len(line) == 0 {
			continue
		}
		if line[len(line)-1] != 0 {
			partial = true
			continue
		}
		var name, kind string
		o := owner{uid: -1}
		for _, field := range bytes.Split(line, []byte{0}) {
			if len(field) < 2 {
				continue
			}
			v := string(field[1:])
			switch field[0] {
			case 'p':
				o.pid, _ = strconv.Atoi(v)
			case 'c':
				o.name = model.Clean(v)
			case 'u':
				if n, e := strconv.Atoi(v); e == nil {
					o.uid = n
				}
			case 't':
				kind = v
			case 'n':
				name = v
			}
		}
		if line[0] == 'p' {
			if o.pid <= 0 || o.uid < 0 {
				partial = true
			}
			out = append(out, o)
			continue
		}
		if line[0] != 'f' || len(out) == 0 {
			partial = true
			continue
		}
		host, raw, e := net.SplitHostPort(name)
		p, err := strconv.Atoi(raw)
		if e != nil || err != nil || p < 1 || p > 65535 || kind != "IPv4" && kind != "IPv6" {
			partial = true
			continue
		}
		if host == "*" {
			host = "0.0.0.0"
			if kind == "IPv6" {
				host = "::"
			}
		}
		ip, err := netip.ParseAddr(host)
		if err != nil {
			partial = true
			continue
		}
		i := len(out) - 1
		out[i].endpoints = append(out[i].endpoints, model.Endpoint{Transport: "tcp", Address: ip.String(), Port: p})
	}
	var good []owner
	for _, o := range out {
		if o.pid <= 0 || len(o.endpoints) == 0 {
			partial = true
			continue
		}
		slices.SortFunc(o.endpoints, func(a, b model.Endpoint) int {
			if a.Port != b.Port {
				return cmp.Compare(a.Port, b.Port)
			}
			return strings.Compare(a.Address, b.Address)
		})
		o.endpoints = slices.Compact(o.endpoints)
		good = append(good, o)
	}
	return good, partial
}

type capped struct {
	data  bytes.Buffer
	limit int
}

func (b *capped) Write(p []byte) (int, error) {
	if b.data.Len()+len(p) > b.limit {
		return 0, fmt.Errorf("scan output too large")
	}
	return b.data.Write(p)
}
func run(ctx context.Context, size int, bin string, args ...string) ([]byte, bool, error) {
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Env = []string{"LC_ALL=C"}
	stdout, stderr := &capped{limit: size}, &capped{limit: 65536}
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	err := cmd.Run()
	if err != nil && ctx.Err() == nil && bin == "/usr/sbin/lsof" && cmd.ProcessState != nil && cmd.ProcessState.ExitCode() == 1 && stderr.data.Len() == 0 && stdout.data.Len() == 0 {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("listener scan failed")
	}
	return stdout.data.Bytes(), stderr.data.Len() > 0, nil
}
func Scan(parent context.Context) (model.Snapshot, error) {
	ctx, cancel := context.WithTimeout(parent, 3*time.Second)
	defer cancel()
	b, warn, err := run(ctx, 4<<20, "/usr/sbin/lsof", "-nP", "-iTCP", "-sTCP:LISTEN", "-F0pcuftn")
	if err != nil {
		return model.Snapshot{}, err
	}
	owners, partial := parse(b)
	s := model.Snapshot{Schema: 1, Source: "live", Zone: model.Zone(), Partial: warn || partial, Targets: []model.Target{}}
	shared := map[model.Endpoint]int{}
	for _, o := range owners {
		for _, e := range o.endpoints {
			shared[e]++
		}
	}
	for _, o := range owners {
		if ctx.Err() != nil {
			return model.Snapshot{}, ctx.Err()
		}
		t := inspect(ctx, o)
		for _, ep := range t.Endpoints {
			if shared[ep] > 1 && t.Protected == nil {
				t.Protected = model.Ptr("shared")
			}
		}
		s.Targets = append(s.Targets, t)
	}
	s.At = time.Now().UTC()
	return s, nil
}

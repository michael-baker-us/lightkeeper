package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"lightkeeper/internal/discovery"
	"lightkeeper/internal/model"
	"lightkeeper/internal/transport"
)

func read(ctx context.Context, start bool) (model.Snapshot, string, error) {
	var s model.Snapshot
	var f *model.Fault
	if start {
		s, f = liveList(ctx)
	} else {
		s, f = list()
	}
	if f == nil {
		return s, "LIVE", nil
	}
	s, e := discovery.Scan(ctx)
	if start && e == nil {
		s.Notice = "Read only · " + f.Message
	}
	return s, "READ ONLY", e
}

func list() (model.Snapshot, *model.Fault) {
	var s model.Snapshot
	f := transport.Call(transport.Home(), model.Request{V: 1, ID: "cli", Op: "list"}, &s)
	if f == nil && (s.Source != "live" || s.Schema != 1) {
		f = model.Err("unavailable", "Incompatible service")
	}
	return s, f
}

func write(q model.Request) *model.Fault {
	var r model.Result
	return transport.Call(transport.Home(), q, &r)
}

func mutate(ctx context.Context, args []string, id string, yes, interactive bool) int {
	q := model.Request{V: 1, ID: "cli", Op: args[0]}
	n := 2
	if q.Op == "at" || q.Op == "lease" {
		n = 3
	}
	if len(args) != n {
		return fail(2, usage)
	}
	port, err := strconv.Atoi(args[1])
	if err != nil || port < 1 || port > 65535 {
		return fail(2, "Invalid port")
	}
	if q.Op == "lease" {
		q.Seconds = model.Duration(args[2])
		if q.Seconds == 0 {
			return fail(2, "Use whole minutes or hours from 1m to 8760h")
		}
	}
	now := time.Now()
	if q.Op == "at" {
		q.Zone = model.Zone()
		loc, err := time.LoadLocation(q.Zone)
		if err != nil {
			return fail(2, "Unknown local zone")
		}
		now = now.In(loc)
		d, err := model.Curfew(now, args[2])
		if err != nil {
			return fail(2, err.Error())
		}
		q.Deadline = model.Ptr(d.UTC())
	}
	if q.Op != "release" && (!interactive || yes) && (!yes || id == "") {
		return fail(2, "Use --yes and --target ID for unattended changes")
	}
	s, f := liveList(ctx)
	if f != nil {
		return problem(f)
	}
	t, f := s.Resolve(port, id)
	if f != nil {
		return problem(f)
	}
	if t.Protected != nil {
		return fail(4, "Protected · "+*t.Protected)
	}
	if s.Partial {
		return fail(5, "Incomplete scan")
	}
	q.Revision = t.Revision
	q.Target = t.ID
	if q.Op != "release" && !yes {
		plan, f := q.Plan(now, s.Zone)
		if f != nil {
			return problem(f)
		}
		when := "now"
		if plan.Deadline != nil {
			when = model.When(now, *plan.Deadline)
		}
		fmt.Fprintf(os.Stderr, "Stop %s (PID %d) %s · %s? [y/N] ", t.Owner, t.PID, t.Scope(), when)
		go keepAlive(ctx)
		answer, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil || strings.ToLower(strings.TrimSpace(answer)) != "y" {
			return fail(1, "Cancelled")
		}
	}
	var r model.Result
	if f := transport.Call(transport.Home(), q, &r); f != nil {
		return problem(f)
	}
	label := "No limit · still running"
	if r.Status != "" {
		label = r.Status
	} else if r.Deadline != nil {
		label = r.Mode + " · " + model.When(now, *r.Deadline)
	}
	fmt.Println(t.Owner, t.Scope(), label)
	return 0
}

// A person reviewing the confirmation may take longer than the idle timeout.
func keepAlive(ctx context.Context) {
	tick := time.NewTicker(5 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			if _, f := list(); f != nil {
				return
			}
		}
	}
}

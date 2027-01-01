// Package demo owns a private, deterministic simulation. No system adapter.
package demo

import (
	"lightkeeper/internal/model"
	"slices"
	"time"
)

type Demo struct{ S model.Snapshot }

func New() *Demo { return &Demo{Snapshot()} }
func (d *Demo) Advance(dt time.Duration) {
	d.S.At = d.S.At.Add(dt)
	d.S.Sequence++
	var pending []model.StopProgress
	for _, stop := range d.S.Stopping {
		// Simulate a graceful exit on the first normal two-second scan.
		if _, present := d.S.Find(stop.Target); present && d.S.At.Sub(stop.StartedAt) < 2*time.Second {
			pending = append(pending, stop)
			continue
		}
		d.S.Targets = slices.DeleteFunc(d.S.Targets, func(t model.Target) bool { return t.ID == stop.Target })
		d.S.Notice = stop.Owner + " stopped (demo)"
	}
	d.S.Stopping = pending
	d.S.Targets = slices.DeleteFunc(d.S.Targets, func(t model.Target) bool {
		if end := t.Schedule.Deadline; end != nil && !end.After(d.S.At) {
			d.S.Notice = t.Owner + " stopped on schedule (demo)"
			return true
		}
		return false
	})
}
func (d *Demo) Apply(r model.Request) *model.Fault {
	for i, t := range d.S.Targets {
		if t.ID != r.Target {
			continue
		}
		if t.Protected != nil {
			return model.Err("protected", "Protected · "+*t.Protected)
		}
		if t.Revision != r.Revision {
			return model.Err("stale_target", "Review this target again")
		}
		plan, e := r.Plan(d.S.At, d.S.Zone)
		if e != nil {
			return e
		}
		if r.Op == "stop" {
			d.S.Notice = ""
			d.S.Stopping = append([]model.StopProgress{t.StopProgress(d.S.At)}, d.S.Stopping...)
		}
		t.Schedule = plan
		t.Revision++
		d.S.Targets[i] = t
		return nil
	}
	return model.Err("not_found", "Listener gone")
}

// Stack keeps the standard demo intact and gives Snowshift ten distinct
// ports across three processes for exploring grouping and action scope.
func Stack() *Demo {
	d := New()
	base, _ := d.S.Find("demo-snowshift")
	for index, proc := range []struct {
		name        string
		first, last int
	}{{"snowshift-background-worker-service", 4100, 4104}, {"python", 4105, 4108}} {
		t := base
		t.ID = "demo-stack-" + proc.name
		t.PID += index + 1
		t.Executable = proc.name
		t.Web = false
		t.RSS = model.Ptr(uint64(96+index*48) << 20)
		t.Schedule = model.Schedule{Mode: "none"}
		t.Endpoints = nil
		for port := proc.first; port <= proc.last; port++ {
			t.Endpoints = append(t.Endpoints, model.Endpoint{Transport: "tcp", Address: "127.0.0.1", Port: port})
		}
		d.S.Targets = append(d.S.Targets, t)
	}
	return d
}

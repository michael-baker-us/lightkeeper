// Package demo owns a private, deterministic simulation. No system adapter.
package demo

import (
	"portside/internal/model"
	"slices"
	"time"
)

type Demo struct{ S model.Snapshot }

func New() *Demo { return &Demo{Snapshot()} }
func (d *Demo) Advance(dt time.Duration) {
	d.S.At = d.S.At.Add(dt)
	d.S.Sequence++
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
			d.S.Targets = slices.Delete(d.S.Targets, i, i+1)
		} else {
			t.Schedule = plan
			t.Revision++
			d.S.Targets[i] = t
		}
		return nil
	}
	return model.Err("not_found", "Listener gone")
}

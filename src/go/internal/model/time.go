package model

import (
	"fmt"
	"regexp"
	"strconv"
	"time"
)

var duration = regexp.MustCompile("^[1-9][0-9]{0,5}[mh]$")

func Duration(s string) int {
	if !duration.MatchString(s) {
		return 0
	}
	n, _ := strconv.Atoi(s[:len(s)-1])
	if s[len(s)-1] == 'h' {
		n *= 60
	}
	if n > 525600 {
		return 0
	}
	return n * 60
}

// Enumerate offsets on both sides of a transition. Date alone normalizes
// missing times and can choose the later copy of a repeated wall time.
func Curfew(now time.Time, input string) (time.Time, error) {
	clock, err := time.Parse("15:04", input)
	if err != nil || len(input) != 5 {
		return time.Time{}, fmt.Errorf("Use HH:MM")
	}
	loc := now.Location()
	for day := 0; day <= 1; day++ {
		wall := time.Date(now.Year(), now.Month(), now.Day()+day, clock.Hour(), clock.Minute(), 0, 0, time.UTC)
		var best time.Time
		exists := false
		for _, h := range []int{-24, 0, 24} {
			_, offset := wall.Add(time.Duration(h) * time.Hour).In(loc).Zone()
			candidate := wall.Add(-time.Duration(offset) * time.Second).In(loc)
			if candidate.Format("2006-01-02 15:04") != wall.Format("2006-01-02 15:04") {
				continue
			}
			exists = true
			if candidate.After(now) && (best.IsZero() || candidate.Before(best)) {
				best = candidate
			}
		}
		if !exists {
			return time.Time{}, fmt.Errorf("Time skipped by clock change")
		}
		if !best.IsZero() {
			return best, nil
		}
	}
	return time.Time{}, fmt.Errorf("No future occurrence")
}
func When(now, d time.Time) string {
	d = d.In(now.Location())
	day := d.Format("Jan 02")
	if d.Format(time.DateOnly) == now.Format(time.DateOnly) {
		day = "Today"
	} else if d.Format(time.DateOnly) == now.AddDate(0, 0, 1).Format(time.DateOnly) {
		day = "Tomorrow"
	}
	return day + d.Format(" 15:04:05 -07:00")
}
func Left(d time.Duration) string {
	if d <= 0 {
		return "due"
	}
	if d < time.Minute {
		return fmt.Sprintf("%ds", (d+time.Second-1)/time.Second)
	}
	n := int((d + time.Minute - 1) / time.Minute)
	if n%60 == 0 {
		return fmt.Sprintf("%dh", n/60)
	}
	return fmt.Sprintf("%dm", n)
}
func (t Target) Label(now time.Time) string {
	if t.Protected != nil {
		return "Protected"
	}
	if d := t.Schedule.Deadline; d != nil {
		if t.Schedule.Mode == "curfew" {
			return d.In(now.Location()).Format("15:04")
		}
		return Left(d.Sub(now)) + " left"
	}
	return "No limit"
}
func (t Target) Limit(now time.Time) string {
	if d := t.Schedule.Deadline; d != nil {
		return When(now, *d)
	}
	if t.Protected != nil {
		return "Protected · " + *t.Protected
	}
	return "No limit"
}
func (r Request) Plan(now time.Time, zone string) (Schedule, *Fault) {
	switch r.Op {
	case "release", "stop":
		return Schedule{Mode: "none"}, nil
	case "lease":
		if r.Seconds >= 60 && r.Seconds <= 31536000 && r.Seconds%60 == 0 {
			return Schedule{"lease", Ptr(now.UTC().Add(time.Duration(r.Seconds) * time.Second))}, nil
		}
	case "at":
		if r.Deadline != nil && zone == r.Zone {
			if loc, e := time.LoadLocation(zone); e == nil {
				d, e := Curfew(now.In(loc), r.Deadline.In(loc).Format("15:04"))
				if e == nil && d.Equal(*r.Deadline) {
					return Schedule{"curfew", Ptr(d.UTC())}, nil
				}
			}
		}
	}
	return Schedule{}, Err("invalid_request", "Invalid or expired schedule. Check the time and confirm again.")
}

package model_test

import (
	"lightkeeper/internal/demo"
	"lightkeeper/internal/model"
	"testing"
	"time"
)

func TestStats(t *testing.T) {
	s := demo.Snapshot()
	n, c, r := s.Stats()
	if n != 6 || c != 3 || r != 1460<<20 {
		t.Fatal(n, c, r>>20)
	}
	if model.Clean("\033]0;secret\007a\n\033[31mB\033[0m") != "aB" {
		t.Fatal()
	}
}
func TestShortUptime(t *testing.T) {
	now := time.Unix(0, 0)
	if (model.Target{}).ShortUptime(now) != "—" {
		t.Fatal("invented an uptime")
	}
	for seconds, want := range map[int]string{
		-1: "0s", 59: "59s", 60: "1m", 3600: "1h", 4680: "1h 18m", 86399: "23h 59m",
		86400: "1d", 185000: "2d 3h", 105*86400 + 3600: "105d",
	} {
		target := model.Target{Started: model.Ptr(now.Add(-time.Duration(seconds) * time.Second))}
		if got := target.ShortUptime(now); got != want {
			t.Fatalf("%d seconds: got %q, want %q", seconds, got, want)
		}
	}
}

func TestClock(t *testing.T) {
	for _, bad := range []string{"0m", "1.5m", "-1m", "5", "525601m", "8761h", "99999999999h", ""} {
		if model.Duration(bad) != 0 {
			t.Fatal(bad)
		}
	}
	z := demo.Snapshot().Location()
	for _, v := range [][3]string{{"2026-03-08T06:00:00Z", "02:30", ""}, {"2026-11-01T05:00:00Z", "01:30", "2026-11-01T05:30:00Z"}, {"2026-11-01T05:31:00Z", "01:30", "2026-11-01T06:30:00Z"}, {"2026-12-30T22:00:00Z", "17:00", "2026-12-31T22:00:00Z"}} {
		now, _ := time.Parse(time.RFC3339, v[0])
		d, e := model.Curfew(now.In(z), v[1])
		if e != nil && v[2] != "" || e == nil && d.UTC().Format(time.RFC3339) != v[2] {
			t.Fatal(v, d, e)
		}
	}
}

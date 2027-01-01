package tui

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"lightkeeper/internal/model"
)

func TestStopProgressEndsWithListener(t *testing.T) {
	m := fixture()
	original := m.sel()
	driveDemo(t, m, "x", "y")
	if _, present := m.s.Find(original.ID); !present || !strings.Contains(m.render(), "Stopping Snowshift :5173") {
		t.Fatal(m.render())
	}
	m.sim.Advance(time.Second)
	m.accept(m.sim.S, "DEMO")
	for _, size := range [][2]int{{80, 24}, {46, 10}} {
		m.w, m.h = size[0], size[1]
		got := m.render()
		if strings.Contains(got, "Up to") || !strings.Contains(got, ":5173") || !strings.Contains(got, "━") {
			t.Fatal(got)
		}
	}
	m.sim.Advance(time.Second)
	m.accept(m.sim.S, "DEMO")
	if _, present := m.s.Find(original.ID); present || m.stopProgress() != "" || !strings.Contains(m.render(), "Snowshift stopped (demo)") {
		t.Fatal(m.render())
	}
}

func TestStopProgressWaitsForService(t *testing.T) {
	m := fixture()
	target := m.sel()
	m.s.Stopping = []model.StopProgress{target.StopProgress(m.now)}
	driveDemo(t, m, "x")
	if m.mode != "" || !strings.Contains(m.render(), "Stopping…") || strings.Contains(m.render(), "x stop") {
		t.Fatal(m.render())
	}
	m.now = m.now.Add(6 * time.Second)
	if !strings.Contains(m.render(), "Stopping Snowshift :5173") {
		t.Fatal(m.render())
	}
	m.feedback("Stop outcome uncertain")
	if !strings.Contains(m.render(), "Stop outcome uncertain") {
		t.Fatal(m.render())
	}
	m.status = "STALE"
	if m.stopProgress() != "" || m.stopping(target.ID) {
		t.Fatal("stale progress")
	}
}

func TestStopFeedbackDuringRequestAndFailure(t *testing.T) {
	m := modeFixture()
	m.write = func(model.Request) *model.Fault {
		return model.Err("stop_failed", "Graceful stop failed")
	}
	modeKey(m, 'x')
	submit := modeKey(m, 'y')
	if submit == nil || !strings.Contains(m.render(), "Stopping Snowshift :5173") {
		t.Fatal(m.render())
	}
	batch := submit().(tea.BatchMsg)
	m.Update(batch[0]())
	if m.stopProgress() != "" || !strings.Contains(m.render(), "Graceful stop failed") {
		t.Fatal(m.render())
	}
}

func TestStopProgressIgnoresRemovedTargetsFromOlderService(t *testing.T) {
	m := modeFixture()
	old := m.sel()
	s := m.s
	s.Stopping = []model.StopProgress{old.StopProgress(m.now)}
	m.sendingStop = old.ID
	s.Targets = nil
	m.accept(s, "LIVE")
	if m.stopProgress() != "" || len(s.Stopping) != 1 {
		t.Fatal("orphaned progress or changed original snapshot")
	}
}

func TestStopSweepLoopsOnlyWhileActive(t *testing.T) {
	m := fixture()
	if m.startSweep() != nil {
		t.Fatal("idle animation")
	}
	driveDemo(t, m, "x", "y")
	start, now := m.stopProgress(), m.now
	if m.sweepFrame == 0 || m.startSweep() != nil {
		t.Fatal("expected one active timer")
	}
	for i := 0; i < sweepFrames; i++ {
		if _, cmd := m.Update(sweepTick{}); cmd == nil || !m.now.Equal(now) {
			t.Fatal("animation stopped or changed the clock")
		}
		if i == sweepFrames/2 && strings.Count(m.stopProgress(), "━") <= strings.Count(start, "━") {
			t.Fatal("bar did not grow")
		}
	}
	if m.stopProgress() != start {
		t.Fatal("bar did not repeat")
	}
	m.sim.Advance(2 * time.Second)
	m.accept(m.sim.S, "DEMO")
	if _, cmd := m.Update(sweepTick{}); cmd != nil || m.sweepFrame != 0 || m.stopProgress() != "" {
		t.Fatal("animation outlived listener")
	}
}

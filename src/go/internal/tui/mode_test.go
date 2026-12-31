package tui

import (
	"context"
	"errors"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"lightkeeper/internal/demo"
	"lightkeeper/internal/model"
)

func modeFixture() *state {
	s := demo.Stack().S
	s.Source = "live"
	s.Sequence = 1
	m := &state{w: 100, h: 30, ctx: context.Background()}
	m.read = func(context.Context, bool) (model.Snapshot, string, error) { return s, "LIVE", nil }
	m.write = func(model.Request) *model.Fault { panic("unexpected write") }
	m.accept(s, "LIVE")
	m.selectRow("demo-snowshift/5173")
	return m
}

func modeKey(m *state, key rune) tea.Cmd {
	_, cmd := m.Update(tea.KeyPressMsg{Code: key, Text: string(key)})
	return cmd
}

func TestReadOnlyMode(t *testing.T) {
	m := modeFixture()
	key := m.sel().key()
	deadline := m.sel().Schedule.Deadline
	if !m.writable() {
		t.Fatal("normal connected dashboard should be live")
	}
	modeKey(m, 'm')
	m.Update(refresh{m.s, "LIVE", nil})
	v := m.render()
	if m.writable() || !strings.Contains(v, "READ ONLY") || !strings.Contains(v, "m live") || strings.Contains(v, "l lease") || strings.Contains(v, "x stop") {
		t.Fatal(v)
	}
	for _, k := range "lcrx" {
		if modeKey(m, k) != nil || m.draft.Target != "" || m.mode != "" {
			t.Fatalf("accepted %c", k)
		}
	}
	cmd := modeKey(m, 'm')
	if cmd == nil || m.writable() {
		t.Fatal("must check service before enabling live mode")
	}
	m.Update(cmd())
	if !m.writable() || m.sel().key() != key || m.sel().Schedule.Deadline != deadline || !strings.Contains(m.render(), "LIVE") {
		t.Fatal(m.render())
	}
	modeKey(m, 'l')
	for _, k := range "45m" {
		modeKey(m, k)
	}
	if m.input != "45m" || !m.writable() {
		t.Fatal("minute suffix toggled mode")
	}
	m.Update(refresh{state: "READ ONLY"})
	if m.mode != "" || m.writable() || m.draft.Target != "" || m.status != "STALE" || m.sel().Schedule.Deadline != deadline {
		t.Fatal("disconnect left a draft or lost a deadline")
	}
	m.Update(refresh{m.s, "LIVE", nil})
	if m.writable() {
		t.Fatal("reconnect enabled changes without a keypress")
	}
}

func TestReadOnlyFallback(t *testing.T) {
	m := modeFixture()
	m.readOnly = true
	connected := refresh{m.s, "LIVE", nil}
	for _, r := range []refresh{{state: "READ ONLY"}, {s: model.Snapshot{Partial: true}, state: "LIVE"}, {err: errors.New("disconnected")}} {
		modeKey(m, 'm')
		m.Update(r)
		if m.writable() || m.enablingLive {
			t.Fatal("unavailable service unlocked dashboard")
		}
		m.Update(connected)
		if m.writable() {
			t.Fatal("automatic refresh unlocked dashboard")
		}
	}
	cmd := modeKey(m, 'm')
	modeKey(m, 'm')
	m.Update(cmd())
	if m.writable() {
		t.Fatal("cancelled unlock completed")
	}
	modeKey(m, '/')
	modeKey(m, 'm')
	if m.input != "m" || m.writable() {
		t.Fatal("mode key intercepted a search")
	}
}

func TestDemoStaysIsolated(t *testing.T) {
	m := fixture()
	if modeKey(m, 'm') != nil || m.status != "DEMO" || m.enablingLive || !m.writable() {
		t.Fatal("live mode in demo")
	}
}

func TestRequestLiveDuringPassiveScan(t *testing.T) {
	m := modeFixture()
	m.readOnly, m.status = true, "SCANNING"
	var starts int
	m.read = func(_ context.Context, start bool) (model.Snapshot, string, error) {
		if start {
			starts++
			return m.s, "LIVE", nil
		}
		return m.s, "READ ONLY", nil
	}
	passive := m.scan()
	if modeKey(m, 'm') != nil {
		t.Fatal("concurrent scan")
	}
	_, start := m.Update(passive())
	if start == nil || starts != 0 || m.writable() {
		t.Fatal("expected one queued start")
	}
	m.Update(start())
	if starts != 1 || !m.writable() {
		t.Fatal("live mode failed")
	}
	m.Update(m.scan()())
	if starts != 1 || m.writable() || m.status != "STALE" {
		t.Fatal("ordinary polling restarted a lost service or left actions unlocked")
	}
}

package tui

import (
	tea "charm.land/bubbletea/v2"
	"context"
	"fmt"
	"lightkeeper/internal/demo"
	"lightkeeper/internal/model"
	"os"
	"strings"
	"testing"
	"time"
)

func fixture() *state {
	d := demo.New()
	m := &state{sim: d, work: newWorkspaceState(), w: 100, h: 30}
	m.accept(d.S, "DEMO")
	m.selectRow("demo-snowshift/5173")
	m.sample()
	return m
}
func TestScreens(t *testing.T) {
	m := fixture()
	for _, size := range [][2]int{{100, 30}, {80, 24}, {60, 20}, {46, 10}, {20, 5}} {
		m.w, m.h = size[0], size[1]
		v := m.render()
		for _, l := range strings.Split(v, "\n") {
			if width(l) > m.w {
				t.Fatal(l)
			}
		}
		if m.w >= 60 {
			if !strings.Contains(v, "Snowshift") || !strings.Contains(v, "18m left") || !strings.Contains(v, "quit") {
				t.Fatal(v)
			}
			path := fmt.Sprintf("testdata/%dx%d.txt", m.w, m.h)
			checkScreen(t, path, v)
		}
	}
}

func checkScreen(t *testing.T, path string, v string) {
	t.Helper()
	lines := strings.Split(strings.TrimRight(v, " \n"), "\n")
	for i := range lines {
		lines[i] = strings.TrimRight(lines[i], " ")
	}
	v = strings.Join(lines, "\n") + "\n"
	if os.Getenv("UPDATE") == "1" {
		if err := os.WriteFile(path, []byte(v), 0644); err != nil {
			t.Fatal(err)
		}
	}
	b, err := os.ReadFile(path)
	if err != nil || string(b) != v {
		t.Fatalf("%s changed\n%s", path, v)
	}
}

func TestGroupedProcessScreen(t *testing.T) {
	m := stack()
	m.fullProcess, m.grouped = true, true
	m.filter()
	m.fold(false)
	m.fold(true)
	m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	checkScreen(t, "testdata/grouped-full-80x24.txt", m.render())
}

func TestKey(t *testing.T) {
	m := fixture()
	press := func(s string) {
		for _, r := range s {
			m.key(tea.KeyPressMsg{Code: r, Text: string(r)})
		}
		m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
	}
	press("l45m")
	if m.sel().Label(m.now) != "45m left" {
		t.Fatal(m.render())
	}
	press("c18:00")
	if m.sel().Label(m.now) != "18:00" {
		t.Fatal(m.render())
	}
	press("r")
	if m.sel().Schedule.Mode != "none" {
		t.Fatal()
	}
	press("xn")
	if len(m.rows) != 6 {
		t.Fatal()
	}
	press("xy")
	if len(m.rows) != 6 || !m.stopping(m.sel().ID) {
		t.Fatal("missing stop in progress")
	}
	m.sim.Advance(2 * time.Second)
	m.accept(m.sim.S, "DEMO")
	if len(m.rows) != 5 || m.stopProgress() != "" {
		t.Fatal()
	}
}
func TestResponsive(t *testing.T) {
	m := fixture()
	m.sim = nil
	m.ctx = context.Background()
	a := m.sel().Target
	m.s.Targets = nil
	for i := 0; i < 200; i++ {
		a.ID = fmt.Sprint(i)
		a.Owner = strings.Repeat("工⚓️", 100)
		m.s.Targets = append(m.s.Targets, a)
	}
	m.filter()
	wait := make(chan struct{})
	defer close(wait)
	m.read = func(context.Context, bool) (model.Snapshot, string, error) { <-wait; return model.Snapshot{}, "", nil }
	cmd := m.scan()
	go cmd()
	start := time.Now()
	for i := 0; i < 60; i++ {
		m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
		key := m.sel().key()
		m.key(tea.KeyPressMsg{Code: 's', Text: "s"})
		if m.sel().key() != key {
			t.Fatal()
		}
		m.render()
	}
	t.Log("60 key+sort+render cycles while blocked", time.Since(start))
}
func TestCancelledAndFrozen(t *testing.T) {
	m := fixture()
	key := func(r rune) { m.key(tea.KeyPressMsg{Code: r, Text: string(r)}) }
	key('x')
	s := m.sim.S
	s.Targets[1].Revision++
	m.accept(s, "DEMO")
	key('y')
	if len(m.rows) != 6 || m.mode != "" {
		t.Fatal("stale confirm")
	}
	key(' ')
	m.sim.Advance(18 * time.Minute)
	m.accept(m.sim.S, "DEMO")
	if len(m.rows) != 5 || m.sel().ID == "demo-snowshift" {
		t.Fatal("clock paused")
	}
	m.paint.ascii = true
	for _, r := range m.render() {
		if r > 127 {
			t.Fatalf("not ASCII %q", r)
		}
	}
}

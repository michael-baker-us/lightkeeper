package tui

import (
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"lightkeeper/internal/demo"
	"lightkeeper/internal/model"
)

func stack() *state {
	d := demo.Stack()
	m := &state{sim: d, work: newWorkspaceState(), w: 80, h: 24}
	m.accept(d.S, "DEMO")
	m.selectRow("demo-snowshift/5173")
	return m
}

func TestGrouping(t *testing.T) {
	s := demo.Stack().S
	rows := GroupedRows(s)
	if len(rows) != 6 {
		t.Fatal(len(rows))
	}
	r := rows[1]
	g := r.Group
	if g == nil || r.ID != "" || g.Processes != 3 || g.Timed != 1 || len(g.Ports) != 10 || g.PortList() != "4100-4108, 5173" || r.Memory() != "582 MiB" || r.Schedule.Deadline == nil || r.Schedule.Deadline.Sub(s.At) != 18*time.Minute {
		t.Fatal(r, g)
	}
	for _, order := range []int{1, 2} {
		if got := (portView{order: order, descending: order == 1}).groups(s, "")[0]; got.key() != r.key() {
			t.Fatal("unexpected group order", order, got)
		}
	}
	if got := (portView{}).groups(s, ":5173"); len(got) != 1 || got[0].ID != "demo-snowshift" {
		t.Fatal(got)
	}
	if got := (portView{}).groups(s, "410"); len(got) != 1 || len(got[0].Group.Ports) != 9 || got[0].Group.Timed != 0 {
		t.Fatal(got)
	}
}

func TestHideProtected(t *testing.T) {
	m := fixture()
	press := func(key rune) { m.Update(tea.KeyPressMsg{Code: key, Text: string(key)}) }
	press('h')
	press('s')
	m.accept(m.sim.S, "DEMO")
	view := m.render()
	if m.sel().Port != 5173 || len(m.rows) != 4 || !strings.Contains(view, "4 ports") ||
		!strings.Contains(view, "1.14 GiB") || strings.Contains(view, "PostgreSQL") {
		t.Fatal(view)
	}
	press('l')
	press('1')
	press('h')
	if !m.hideProtected || m.input != "1h" {
		t.Fatal("hour suffix toggled filter")
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	for _, c := range "/postgres" {
		press(c)
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if len(m.rows) != 0 || !strings.Contains(m.render(), "h shows protected") {
		t.Fatal(m.render())
	}
	press('h')
	press('x')
	if len(m.rows) != 1 || m.sel().Port != 5432 || m.sel().Protected == nil || m.draft.Target != "" {
		t.Fatal("restored listener lost its protection or search was cleared")
	}
}

func TestHideProtectedBeforeGrouping(t *testing.T) {
	m := fixture()
	s := m.s
	visible, protected := s.Targets[1], s.Targets[3]
	protected.Root = visible.Root
	s.Targets = []model.Target{visible, protected}
	m.grouped = true
	m.folds.collapsed = true
	m.accept(s, "DEMO")
	if m.sel().Group == nil || m.sel().Group.Protected != 1 {
		t.Fatal("missing mixed group")
	}
	m.Update(tea.KeyPressMsg{Code: 'h', Text: "h"})
	if len(m.rows) != 1 || m.sel().Port != 5173 || m.sel().Group != nil || m.sel().Memory() != "342 MiB" {
		t.Fatal(m.render())
	}
	s.Targets = []model.Target{protected}
	m.accept(s, "DEMO")
	if len(m.rows) != 0 || m.sel().ID != "" || !strings.Contains(m.render(), "All ports protected") {
		t.Fatal(m.render())
	}
	m.Update(tea.KeyPressMsg{Code: 'h', Text: "h"})
	if m.sel().Port != 5432 {
		t.Fatal(m.render())
	}
}

func TestGroupBoundaries(t *testing.T) {
	s := demo.Stack().S
	a, b := s.Targets[6], s.Targets[7]
	b.Root = model.Ptr("/other/snowshift")
	s.Targets = []model.Target{a, b}
	if got := GroupedRows(s); len(got) != 2 {
		t.Fatal("different worktrees merged")
	}
	a.Root = nil
	b.Root = nil
	s.Targets = []model.Target{a, b}
	if got := GroupedRows(s); len(got) != 2 || got[0].Group.Processes != 1 || got[1].Group.Processes != 1 {
		t.Fatal("unrelated processes merged")
	}
	a.Owner = "Python"
	a.Root = model.Ptr("/repo")
	b.Root = model.Ptr("/repo")
	b.Endpoints = append(b.Endpoints, a.Endpoints[0])
	b.RSS = nil
	b.Protected = model.Ptr("shared")
	s.Targets = []model.Target{a, b}
	row := (portView{}).groups(s, "repo")[0]
	if row.Owner != "repo" || row.Group == nil || row.Group.Protected != 1 || row.Memory() != "96 MiB+" || len(row.Group.Members) != 10 || len(row.Group.Ports) != 9 {
		t.Fatal(row)
	}
}

func TestGroupControls(t *testing.T) {
	m := stack()
	press := func(key string) {
		switch key {
		case "enter":
			m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
		case "left":
			m.Update(tea.KeyPressMsg{Code: tea.KeyLeft})
		case "esc":
			m.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
		default:
			for _, c := range key {
				m.Update(tea.KeyPressMsg{Code: c, Text: string(c)})
			}
		}
	}
	press("g")
	if !m.sel().child || m.sel().Port != 5173 {
		t.Fatal("grouping lost the selected port")
	}
	press("G")
	if m.sel().Group == nil {
		t.Fatal("selected listener lost")
	}
	for _, key := range []string{"x", "r", "l", "c"} {
		press(key)
		if m.mode != "" || m.draft.Target != "" || m.sel().Group.Timed != 1 {
			t.Fatal(key)
		}
	}
	press("g")
	if m.sel().Port != 5173 {
		t.Fatal("lost selected port")
	}
	press("g")
	press("enter")
	press("j")
	if m.sel().Port != 4100 {
		t.Fatal(m.render())
	}
	press("s")
	m.accept(m.sim.S, "DEMO")
	if m.sel().Port != 4100 {
		t.Fatal("lost member on sort or refresh")
	}
	press("l45m")
	press("enter")
	if m.sel().Label(m.now) != "45m left" {
		t.Fatal(m.render())
	}
	for _, r := range m.rows {
		if r.child && r.Port >= 4105 && r.Label(m.now) == "45m left" {
			t.Fatal("sibling changed")
		}
	}
	press("left")
	if m.sel().Group == nil || m.sel().Group.Timed != 2 || len(m.rows) != 6 {
		t.Fatal(m.render())
	}
	press("/5173")
	if m.sel().ID != "demo-snowshift" {
		t.Fatal(m.render())
	}
	press("esc")
	if m.sel().Group == nil {
		t.Fatal(m.render())
	}
	press("enter")
	press("j")
	press("x")
	target := m.sel().ID
	m.sim.S.Targets = slices.DeleteFunc(m.sim.S.Targets, func(t model.Target) bool { return t.ID == target })
	m.sim.Advance(time.Second)
	m.accept(m.sim.S, "DEMO")
	if m.mode != "" || m.draft.Target != "" {
		t.Fatal("confirmation outlived its member")
	}
}

func TestGroupLayout(t *testing.T) {
	m := stack()
	m.key(tea.KeyPressMsg{Code: 'g', Text: "g"})
	for _, size := range [][2]int{{100, 30}, {80, 24}, {60, 20}, {46, 10}} {
		m.w, m.h = size[0], size[1]
		for _, open := range []bool{false, true} {
			m.fold(open)
			view := m.render()
			if m.w >= 60 && (!strings.Contains(view, "10 ports") || !strings.Contains(view, "Snowshift") || strings.Contains(view, "Next 18m")) {
				t.Fatal(view)
			}
			for _, line := range strings.Split(view, "\n") {
				if strings.Contains(line, "10 ports") && strings.ContainsAny(line, "━┄●◇∞") {
					t.Fatal("group header contains a status track", line)
				}
				if width(line) > m.w {
					t.Fatal(line)
				}
			}
			if m.w == 80 {
				t.Log("\n" + view)
			}
		}
	}
}

func TestProtectedAppGroup(t *testing.T) {
	s := demo.Stack().S
	a, b := s.Targets[6], s.Targets[7]
	a.Protected, b.Protected = model.Ptr("shared"), model.Ptr("shared")
	a.Root = nil
	a.ApplicationID, b.ApplicationID = "editor", "editor"
	a.Owner, b.Owner = "Visual Studio Code", "Visual Studio Code"
	s.Targets = []model.Target{a, b}
	rows := GroupedRows(s)
	if len(rows) != 1 || rows[0].Group == nil {
		t.Fatal(rows)
	}
	r := rows[0]
	g := r.Group
	if r.key() != "app:editor" || r.Owner != a.Owner || r.Root != nil || r.ID != "" ||
		g.Processes != 2 || g.Protected != 2 || len(g.Ports) != 9 || r.Memory() != "240 MiB" {
		t.Fatal(r, g)
	}
	m := fixture()
	m.grouped = true
	m.accept(s, "DEMO")
	m.fold(true)
	if len(m.rows) != 10 || !strings.Contains(strings.Join(m.groupPanel(r, 6), " "), "PIDs") {
		t.Fatal(m.render())
	}
	for _, child := range m.rows[1:] {
		if !child.child || child.Protected == nil || child.groupKey() != r.key() || child.ID == "" {
			t.Fatal(child)
		}
	}
	m.w = 80
	table := strings.Join(m.table(10, m.columns()), "\n")
	if strings.Count(table, "Protected") != len(g.Members) || strings.Count(table, a.Owner) != 1 || !strings.Contains(table, "PID 8442") || !strings.Contains(table, "PID 8443") {
		t.Fatal(table)
	}
	if match := (portView{}).groups(s, ":4101"); len(match) != 1 || match[0].ID != a.ID {
		t.Fatal(match)
	}
	s.Targets[1].ApplicationID = "other"
	if len(GroupedRows(s)) != 2 {
		t.Fatal("same-named applications merged")
	}
	s.Targets[1].ApplicationID, s.Targets[1].Protected = "editor", nil
	if len(GroupedRows(s)) != 2 {
		t.Fatal("unprotected server merged with application")
	}
}

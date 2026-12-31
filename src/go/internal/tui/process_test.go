package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestFullProcessToggle(t *testing.T) {
	m := stack()
	press := func(key rune) { m.Update(tea.KeyPressMsg{Code: key, Text: string(key)}) }
	press('g')
	m.fold(false)
	m.fold(true)
	press('j')
	key := m.sel().key()
	name := m.sel().Executable
	if m.sel().Port != 4100 || strings.Contains(m.render(), name) {
		t.Fatal(m.render())
	}
	press('p')
	for _, size := range [][2]int{{46, 10}, {46, 14}, {60, 20}, {80, 24}, {100, 30}, {140, 30}} {
		m.w, m.h = size[0], size[1]
		m.accept(m.sim.S, "DEMO")
		press('s')
		v := m.render()
		if !strings.Contains(v, name) || !strings.Contains(v, ":4100") || !strings.Contains(v, "compact") || m.sel().key() != key {
			t.Fatal(v)
		}
		for _, line := range strings.Split(v, "\n") {
			if width(line) != m.w {
				t.Fatal(line)
			}
		}
	}
	press('g')
	if !m.fullProcess || m.sel().key() != key {
		t.Fatal("toggle changed selected listener")
	}
	press('p')
	if m.fullProcess {
		t.Fatal("did not return to compact mode")
	}
	press('/')
	press('p')
	if m.fullProcess || m.input != "p" {
		t.Fatal("toggle consumed a search key")
	}
}

func TestFullProcessWrapping(t *testing.T) {
	m := fixture()
	m.fullProcess = true
	name := strings.Repeat("服務-worker-", 14) + "end"
	m.s.Targets[1].Executable = name
	m.filter()
	for w := 46; w <= 120; w++ {
		m.w, m.h = w, 20
		cols := m.columns()
		parts := m.processLines(m.sel(), cols.process)
		if strings.Join(parts, "") != name {
			t.Fatal("process lost characters", w)
		}
		v := m.render()
		for _, part := range parts {
			if width(part) > m.w-8 || !strings.Contains(v, part) {
				t.Fatal(w, part, v)
			}
		}
		if !strings.Contains(v, "q quit") {
			t.Fatal(v)
		}
	}
}

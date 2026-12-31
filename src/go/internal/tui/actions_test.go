package tui

import (
	"context"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestQuickActions(t *testing.T) {
	m := fixture()
	press := func(key string) tea.Cmd { return m.key(tea.KeyPressMsg{Text: key}) }
	for _, key := range []string{"o", "f"} {
		if press(key) != nil || !strings.Contains(m.notice, "Demo") {
			t.Fatal("external action in demo", key)
		}
	}
	m.sim, m.ctx, m.readOnly, m.status = nil, context.Background(), true, "READ ONLY"
	for _, key := range []string{"o", "f", "y"} {
		if press(key) == nil || m.busy || m.draft.Target != "" {
			t.Fatal("missing read-only action", key)
		}
	}
	m.status = "STALE"
	if press("o") != nil || press("f") != nil {
		t.Fatal("launched from stale selection")
	}
	m.status = "READ ONLY"
	m.selectRow("demo-snowshift/5173")
	press("/")
	press("f")
	press("o")
	press("y")
	if m.input != "foy" {
		t.Fatal(m.input)
	}
	m = stack()
	press("g")
	press("G")
	for _, key := range []string{"o", "y", "f"} {
		if press(key) != nil || !strings.Contains(m.notice, "inside the group") {
			t.Fatal("action on a group", key)
		}
	}
}

func TestActionHelpAndBinding(t *testing.T) {
	m := fixture()
	if !strings.Contains(m.render(), "*:7000") || strings.Contains(m.render(), "*:5173") {
		t.Fatal(m.render())
	}
	m.w, m.h, m.mode = 46, 10, "help"
	text := m.render()
	for _, part := range []string{"o browser", "y copy", "f Finder", "* network", "q quit"} {
		if !strings.Contains(text, part) {
			t.Fatal(text)
		}
	}
}

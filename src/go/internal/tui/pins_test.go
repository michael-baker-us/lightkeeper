package tui

import (
	"context"
	"strings"
	"testing"

	"lightkeeper/internal/project"
)

func TestDashboardPinAcrossTabs(t *testing.T) {
	m := stack()
	m.ctx = context.Background()
	driveDemo(t, m, "g", "P")
	if !m.sel().pinned || !m.sel().child || m.idx != 1 || !strings.Contains(m.render(), "★ Snowshift") {
		t.Fatal(m.render())
	}
	driveDemo(t, m, "left", "P")
	if len(m.pins) != 1 || !strings.Contains(m.notice, "Select a port") {
		t.Fatal(m.render())
	}
	driveDemo(t, m, "h", "F", "F", "F")
	if len(m.rows) != 1 || m.sel().Port != 5173 || !m.sel().pinned {
		t.Fatal(m.render())
	}
	driveDemo(t, m, "tab", "P", "F", "F", "F")
	if m.work.count != 1 || !m.work.rows[m.work.index].Pinned {
		t.Fatal(m.render())
	}
	driveDemo(t, m, "tab", "P", "j", "P", "F", "F", "F", "F", "F")
	if m.files.count != 1 || !m.files.selected().Pinned {
		t.Fatal(m.render())
	}
	driveDemo(t, m, "tab", "tab")
	if m.work.count != 1 {
		t.Fatal(m.render())
	}
	driveDemo(t, m, "tab")
	if m.files.count != 1 {
		t.Fatal(m.render())
	}
	driveDemo(t, m, "P", "tab")
	if m.files.count != 0 || !m.sel().pinned {
		t.Fatal(m.render())
	}
	m.readOnly = true
	driveDemo(t, m, "P")
	if !m.sel().pinned || !strings.Contains(m.notice, "Read only") {
		t.Fatal(m.render())
	}
	m.readOnly = false
	driveDemo(t, m, "P")
	if len(m.rows) != 0 {
		t.Fatal(m.render())
	}
}

func TestPinSortAcrossTabs(t *testing.T) {
	m := stack()
	m.ctx = context.Background()
	driveDemo(t, m, "P")
	for _, reverse := range []bool{false, true} {
		for i, field := range portSorts {
			m.order, m.descending = i, reverse
			m.grouped = false
			m.filter()
			if !m.rows[0].pinned || m.idx != 0 {
				t.Fatal(field, reverse, m.render())
			}
			m.grouped = true
			m.filter()
			if m.rows[0].Group == nil || !m.rows[0].pinned || !m.rows[1].pinned || m.idx != 1 {
				t.Fatal(field, reverse, m.render())
			}
			m.fold(false)
			if !strings.Contains(m.render(), "▸ ★ ") {
				t.Fatal(m.render())
			}
			m.fold(true)
			m.selectRow("demo-snowshift/5173")
		}
		f := fileState{descending: reverse, items: []project.DeveloperFile{
			{Path: "/a", Tool: "Git"}, {Path: "/z", Tool: "Git", Pinned: true}, {Path: "/b", Tool: "Git"},
			{Path: "/y", Tool: "Git", Pinned: true}, {Path: "/0", Tool: "AWS"}, {Path: "/zz", Tool: "Zsh"},
		}}
		for i, field := range fileSorts {
			f.order = i
			f.group = 0
			f.rebuild()
			if f.rows[0].group != "Git" || !f.rows[0].Pinned || !f.rows[1].Pinned || !f.rows[2].Pinned || f.rows[3].Pinned {
				t.Fatal(field, reverse, f.rows)
			}
			if field == "name" && ((f.rows[1].Path == "/z") != reverse || (f.rows[3].Path == "/b") != reverse) {
				t.Fatal(reverse, f.rows)
			}
			f.group = 2
			f.rebuild()
			if !f.rows[0].Pinned || !f.rows[1].Pinned || f.rows[2].Pinned {
				t.Fatal(field, reverse, f.rows)
			}
		}
	}
}

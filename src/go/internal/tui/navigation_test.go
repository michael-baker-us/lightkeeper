package tui

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"lightkeeper/internal/project"
)

// Only demo commands are executed by these key sequences.
func driveDemo(t *testing.T, m *state, keys ...string) {
	t.Helper()
	if m.sim == nil {
		t.Fatal("demo required")
	}
	for _, key := range keys {
		_, cmd := m.Update(tea.KeyPressMsg{Text: key})
		if cmd != nil {
			m.Update(cmd())
		}
	}
}

func TestDashboardNavigation(t *testing.T) {
	m := stack()
	m.ctx = context.Background()
	driveDemo(t, m, "g", "G", "tab")
	if len(m.work.rows) == 0 || !m.work.rows[0].header() || len(m.work.rows) >= m.work.count {
		t.Fatal(m.render())
	}
	driveDemo(t, m, "tab")
	if m.tab != filesTab || m.files.count != 9 || len(m.files.rows) != 9 || !m.files.selected().header() {
		t.Fatal(m.render())
	}
	driveDemo(t, m, "G", "left", "tab")
	if m.sel().Group == nil || !m.sel().Group.Members[0].child || !m.folds.open(m.sel().key()) {
		t.Fatal(m.render())
	}
	driveDemo(t, m, "tab")
	if len(m.work.rows) <= m.work.count {
		t.Fatal("G didn't expand project groups")
	}
	driveDemo(t, m, "/", "hollow", "enter")
	if m.work.count != 1 {
		t.Fatal(m.render())
	}
	driveDemo(t, m, "tab")
	if m.files.open("Added") || m.files.count != 9 {
		t.Fatal(m.render())
	}
	driveDemo(t, m, "/", "npm", "enter", "s", "S")
	if m.files.count != 2 || m.files.rows[0].group != "npm global" {
		t.Fatal(m.render())
	}
	driveDemo(t, m, "tab")
	if m.query != "" || m.order != 0 || len(m.rows) != 16 {
		t.Fatal("view state leaked", m.render())
	}
	driveDemo(t, m, "shift+tab")
	if m.tab != filesTab || m.files.count != 2 || !m.files.descending {
		t.Fatal(m.render())
	}
	driveDemo(t, m, "esc", "F")
	if m.files.count != 6 {
		t.Fatal(m.render())
	}
	driveDemo(t, m, "F")
	if m.files.count != 3 || !strings.Contains(m.render(), "code-review") || !strings.Contains(m.render(), "Instructions") {
		t.Fatal(m.render())
	}
	driveDemo(t, m, "F", "F")
	if m.files.count != 1 || !m.files.open("Added") {
		t.Fatal(m.render())
	}
	driveDemo(t, m, "shift+tab")
	if m.work.count != 1 || m.work.query != "hollow" {
		t.Fatal(m.render())
	}
	driveDemo(t, m, "esc", "esc")
	if m.tab != portsTab {
		t.Fatal(m.render())
	}
}

func TestPortFiltersAndSort(t *testing.T) {
	m := fixture()
	driveDemo(t, m, "F")
	if len(m.rows) != 3 || m.sel().Port != 5173 {
		t.Fatal(m.render())
	}
	driveDemo(t, m, "F")
	if len(m.rows) != 1 || m.sel().Port != 8080 {
		t.Fatal(m.render())
	}
	driveDemo(t, m, "F")
	if len(m.rows) != 2 || m.sel().Protected == nil || strings.Contains(m.render(), "x stop") {
		t.Fatal(m.render())
	}
	driveDemo(t, m, "h", "s")
	if m.filterIndex != 0 || len(m.rows) != 4 || m.rows[0].Port != 8080 {
		t.Fatal(m.render())
	}
	driveDemo(t, m, "S")
	if m.rows[0].Port != 5174 {
		t.Fatal(m.render())
	}
	driveDemo(t, m, "s")
	if m.rows[0].Port != 5174 || m.rows[3].Port != 8080 {
		t.Fatal(m.render())
	}
	driveDemo(t, m, "S")
	if m.rows[0].Port != 5173 || m.rows[3].Port != 8080 {
		t.Fatal(m.render())
	}
	driveDemo(t, m, "s")
	if m.rows[0].Owner != "Gridlock" {
		t.Fatal(m.render())
	}
	driveDemo(t, m, "s")
	if m.rows[0].Executable != "node" {
		t.Fatal(m.render())
	}
	driveDemo(t, m, "x", "tab")
	if m.draft.Target != "" || m.tab != portsTab || len(m.rows) != 4 {
		t.Fatal("tab confirmed a stop or changed views")
	}
}

func TestSortChoicesFollowGrouping(t *testing.T) {
	for _, tc := range []struct {
		fields  []string
		groups  []string
		exclude map[string]string
	}{
		{fileSorts[:], fileGroups[:], map[string]string{"folder": "folder", "tool": "tool", "source": "source"}},
		{projectSorts[:], projectGroups[:], map[string]string{"folder": "folder", "branch": "branch", "activity": "running first"}},
	} {
		for _, group := range tc.groups {
			want := slices.DeleteFunc(slices.Clone(tc.fields), func(field string) bool { return field == tc.exclude[group] })
			for i, field := range want {
				preferred := slices.Index(tc.fields, field)
				if activeSort(tc.fields, preferred, group) != field {
					t.Fatal(group, field)
				}
				next := nextSort(tc.fields, preferred, group)
				if tc.fields[next] != want[(i+1)%len(want)] {
					t.Fatal(group, field, tc.fields[next], want)
				}
			}
		}
	}
}

func TestGroupingTemporarilyFallsBackToName(t *testing.T) {
	m := stack()
	m.ctx = context.Background()
	m.w = 120
	m.work.view.order = slices.Index(projectSorts[:], runningFirst)
	driveDemo(t, m, "tab", "S", "g")
	if !strings.Contains(m.render(), "name↑") {
		t.Fatal(m.render())
	}
	driveDemo(t, m, "S", "g")
	if !strings.Contains(m.render(), "idle first↓") {
		t.Fatal(m.render())
	}
	driveDemo(t, m, "tab", "s", "g", "g", "g") // Folder sort, then folder grouping.
	if !strings.Contains(m.render(), "name↑") {
		t.Fatal(m.render())
	}
	driveDemo(t, m, "g")
	if !strings.Contains(m.render(), "folder↑") {
		t.Fatal(m.render())
	}
	driveDemo(t, m, "g", "g", "g", "s") // From Name, skip Folder and choose Tool.
	if !strings.Contains(m.render(), "tool↑") {
		t.Fatal(m.render())
	}
	driveDemo(t, m, "g", "g")
	if !strings.Contains(m.render(), "tool↑") {
		t.Fatal(m.render())
	}
}

func TestSizeFileOrder(t *testing.T) {
	f := fileState{order: slices.Index(fileSorts[:], "size"), group: slices.Index(fileGroups[:], "none"),
		items: []project.DeveloperFile{
			{Path: "/a", SizeBytes: new(int64(1024))}, {Path: "/b", SizeBytes: new(int64(0))},
			{Path: "/c"}, {Path: "/pin", Pinned: true, SizeBytes: new(int64(50))},
		}}
	for _, desc := range []bool{true, false} {
		f.descending = desc
		f.rebuild()
		if f.rows[0].Path != "/pin" || f.rows[3].Path != "/c" || (f.rows[1].Path == "/a") != desc {
			t.Fatal(desc, f.rows)
		}
	}
}

func TestModifiedFileOrder(t *testing.T) {
	f := fileState{order: slices.Index(fileSorts[:], "modified"), items: []project.DeveloperFile{
		{Path: "/a", ModifiedAt: new(int64(200))}, {Path: "/b", ModifiedAt: new(int64(95))},
		{Path: "/c"}, {Path: "/pin", Pinned: true, ModifiedAt: new(int64(150))},
	}}
	for _, desc := range []bool{true, false} {
		f.descending = desc
		f.rebuild()
		if f.rows[1].Path != "/pin" || f.rows[4].Path != "/c" || (f.rows[2].Path == "/a") != desc {
			t.Fatal(desc, f.rows)
		}
	}
}

func TestFileSortGroupsAndSelection(t *testing.T) {
	f := fileState{items: []project.DeveloperFile{
		{Path: "/a/zeta", Tool: "Git"}, {Path: "/b/middle", Tool: "npm"}, {Path: "/c/alpha", Tool: "SSH"}, {Path: "/a/beta", Tool: "Git"},
	}}
	f.rebuild()
	if f.rows[0].group != "Git" || f.rows[1].Path != "/a/beta" || f.rows[3].group != "npm" {
		t.Fatal(f.rows)
	}
	f.index = 1
	f.group = slices.Index(fileGroups[:], "none")
	f.rebuild()
	if fileSorts[f.order] != "name" || f.rows[0].Path != "/c/alpha" || f.selected().Path != "/a/beta" {
		t.Fatal(f.rows)
	}
	f.group = slices.Index(fileGroups[:], "tool")
	f.descending = true
	f.rebuild()
	if f.rows[0].group != "SSH" || f.rows[5].Path != "/a/zeta" || f.selected().Path != "/a/beta" {
		t.Fatal(f.rows)
	}
	for i, group := range fileGroups {
		f.group = i
		for j, sort := range fileSorts {
			f.order = j
			f.rebuild()
			if f.selected().Path != "/a/beta" || f.count != 4 {
				t.Fatal(group, sort, f.rows)
			}
		}
	}
	f.items = slices.Delete(f.items, 3, 4)
	f.rebuild()
	if f.selected().Path == "/a/beta" || f.index >= len(f.rows) {
		t.Fatal(f.rows)
	}
}

func TestFolderAndFileOrder(t *testing.T) {
	f := fileState{group: slices.Index(fileGroups[:], "folder"), items: []project.DeveloperFile{
		{Path: "/kit10/a", Tool: "Git"}, {Path: "/kit2/z10", Tool: "AWS"},
		{Path: "/kit2/z2", Tool: "Zsh"}, {Path: "/kit3/b", Tool: "npm", Pinned: true},
	}}
	f.rebuild()
	if f.rows[0].group != "/kit3" || f.rows[2].group != "/kit2" || f.rows[3].Name() != "z2" || f.rows[4].Name() != "z10" {
		t.Fatal(f.rows)
	}
	f.order = slices.Index(fileSorts[:], "tool")
	f.rebuild()
	if f.rows[2].group != "/kit2" || f.rows[3].Name() != "z10" {
		t.Fatal(f.rows)
	}
	f.folds.set(f.foldKey("/kit2"), false)
	f.descending = true
	f.rebuild()
	if len(f.rows) != 5 || f.rows[0].group != "/kit3" || f.rows[2].group != "/kit10" || f.rows[4].group != "/kit2" {
		t.Fatal(f.rows)
	}
	f.search = "kit2"
	f.folds.set(f.foldKey("/kit2"), true)
	f.rebuild()
	if f.count != 2 || f.rows[1].Name() != "z2" {
		t.Fatal(f.rows)
	}
}

func TestFileActionsAndRefresh(t *testing.T) {
	m := fixture()
	driveDemo(t, m, "shift+tab", "j")
	for _, key := range []string{"enter", "f", "y", "x", "l", "c"} {
		if m.key(tea.KeyPressMsg{Text: key}) != nil || m.draft.Target != "" {
			t.Fatal(key)
		}
	}
	m.sim = nil
	m.ctx = context.Background()
	m.status = "LIVE"
	m.readOnly = true
	if m.workspaceKey("H") != nil {
		t.Fatal("read only changed project visibility")
	}
	if m.fileKey("enter") != nil {
		t.Fatal("read-only opened an editor")
	}
	home, err := os.MkdirTemp("/tmp", "lightkeeper-files-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(home) })
	t.Setenv("HOME", home)
	t.Setenv("LIGHTKEEPER_HOME", filepath.Join(home, ".lightkeeper"))
	path := filepath.Join(home, ".npmrc")
	if err := os.WriteFile(path, []byte("private fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	cmd := m.readFiles()
	if m.readFiles() != nil {
		t.Fatal("duplicate scan")
	}
	m.Update(cmd())
	if m.files.err != "" || !strings.Contains(m.render(), ".npmrc") || strings.Contains(m.render(), "private fixture") {
		t.Fatal(m.files.err, m.render())
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if got := fileAction(m.ctx, path, "enter")(); !strings.Contains(string(got.(actionResult)), "unavailable") {
		t.Fatal(got)
	}
	m.Update(m.fileKey("r")())
	if strings.Contains(m.render(), ".npmrc") {
		t.Fatal(m.render())
	}
}

func TestViewBadges(t *testing.T) {
	m := fixture()
	m.ctx = context.Background()
	driveDemo(t, m, "g", "F")
	for _, tc := range []struct{ filter, group string }{
		{"Scheduled", "project"}, {"Running", "folder"}, {"Configs", "tool"},
	} {
		for _, w := range []int{46, 80} {
			m.w = w
			screen := m.render()
			if !strings.Contains(screen, "["+tc.filter+"]") ||
				!(strings.Contains(screen, "[by "+tc.group+"]") || strings.Contains(screen, "["+tc.group+"]")) {
				t.Fatal(screen)
			}
		}
		driveDemo(t, m, "tab", "F")
	}
	m.w = 46
	title := m.viewTop("Projects · [Changed] 4", "Git status", strings.Repeat("a", 90), "last activity↓", "")
	if width(title) != m.w || !strings.Contains(title, "[Changed] 4 [Git status]") {
		t.Fatal(title)
	}
	title = m.viewTop("Files · All 9", "none", "", "name↑", "")
	if strings.Contains(title, "[") {
		t.Fatal(title)
	}
}

func TestDashboardWidths(t *testing.T) {
	m := fixture()
	m.ctx = context.Background()
	for _, tab := range []dashboardTab{filesTab, projectsTab, portsTab} {
		if cmd := m.openTab(tab); cmd != nil {
			m.Update(cmd())
		}
		for _, size := range [][2]int{{46, 10}, {60, 20}, {80, 24}, {100, 30}} {
			m.w, m.h = size[0], size[1]
			for _, mode := range []string{"", "help", "find"} {
				m.mode = mode
				screen := m.render()
				lines := strings.Split(screen, "\n")
				if len(lines) != m.h {
					t.Fatal(screen)
				}
				for _, line := range lines {
					if width(line) != m.w {
						t.Fatal(line)
					}
				}
				if mode != "find" && !strings.Contains(screen, "q quit") {
					t.Fatal(screen)
				}
				if mode == "find" && !strings.Contains(screen, "Esc restore") {
					t.Fatal(screen)
				}
				if m.w == 80 && mode == "" && tab != portsTab {
					name := map[dashboardTab]string{filesTab: "files", projectsTab: "projects"}[tab]
					checkScreen(t, "testdata/"+name+"-80x24.txt", screen)
				}
			}
		}
	}
}

func TestUrgentPortStyles(t *testing.T) {
	m := fixture()
	for _, r := range m.rows {
		if r.Schedule.Deadline == nil {
			continue
		}
		end := *r.Schedule.Deadline
		m.now = end.Add(-120 * time.Second)
		if m.tone(r) != red || r.stopLabel(m.now) != "2:00 left" || r.stopLabel(end) != "Due" {
			t.Fatal(r)
		}
		m.now = end.Add(-121 * time.Second)
		if m.tone(r) == red {
			t.Fatal("early warning")
		}
	}
}

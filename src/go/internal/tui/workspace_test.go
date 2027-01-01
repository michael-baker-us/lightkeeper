package tui

import (
	"context"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"lightkeeper/internal/model"
	"lightkeeper/internal/project"
)

func TestWorkspaceNavigation(t *testing.T) {
	m := stack()
	m.ctx = context.Background()
	press := func(code rune) {
		_, cmd := m.Update(tea.KeyPressMsg{Code: code})
		if cmd != nil {
			m.Update(cmd())
		}
	}
	press(tea.KeyTab)
	if len(m.work.rows) != 5 || m.work.rows[0].group != "/Users/demo/Developer" || m.work.rows[0].count != 4 || m.work.index != 1 {
		t.Fatal(m.render())
	}
	if !strings.Contains(m.render(), "Projects") || !strings.Contains(m.render(), "snowshift") {
		t.Fatal(m.render())
	}
	if !strings.Contains(m.render(), "changes↓") || m.work.rows[1].Name != "snowshift" || !strings.Contains(m.render(), "3 changes") || !strings.Contains(m.render(), "Tab files") {
		t.Fatal(m.render())
	}
	press(tea.KeyTab)
	if m.tab != filesTab || !strings.Contains(m.render(), "Files") {
		t.Fatal(m.render())
	}
	press(tea.KeyTab)
	if m.tab == projectsTab || !strings.Contains(m.render(), "Ports · All") {
		t.Fatal(m.render())
	}
	press(tea.KeyTab)
	for _, w := range []int{46, 60, 80, 120} {
		m.w = w
		for _, line := range strings.Split(m.render(), "\n") {
			if width(line) != w {
				t.Fatal(line)
			}
		}
	}
	press(tea.KeyDown)
	press(tea.KeyUp)
	if !strings.Contains(m.render(), "↑2") || !strings.Contains(m.render(), "2 modified") {
		t.Fatal(m.render())
	}
	press('x')
	if m.draft.Target != "" {
		t.Fatal("project targeted")
	}
	press(tea.KeyEnter)
	if m.tab == projectsTab || m.sel().Port != 4100 {
		t.Fatal(m.render())
	}
}

func TestProjectSizeOnDemand(t *testing.T) {
	m := stack()
	m.ctx = t.Context()
	driveDemo(t, m, "tab")
	w := &m.work
	path := w.rows[w.index].Path
	if w.measuring != "" || len(w.sizes) > 0 {
		t.Fatal("unexpected automatic scan")
	}
	cmd := m.workspaceKey("z")
	if cmd == nil || w.measuring != path || !strings.Contains(m.render(), "Measuring") {
		t.Fatal(m.render())
	}
	m.workspaceKey("down")
	if m.workspaceKey("z") != nil {
		t.Fatal("started a second scan")
	}
	m.Update(cmd())
	if w.sizes[path] != "273 MB · 3246 files" || strings.Contains(m.render(), "273 MB") {
		t.Fatal(w.sizes)
	}
	m.workspaceKey("up")
	if !strings.Contains(m.render(), "273 MB") {
		t.Fatal(m.render())
	}
	m.workspaceKey("up")
	if m.workspaceKey("z") != nil {
		t.Fatal("measured group")
	}
}

func TestWorkspaceHideReveal(t *testing.T) {
	m := stack()
	m.ctx = context.Background()
	key := func(k string) {
		if cmd := m.key(tea.KeyPressMsg{Text: k}); cmd != nil {
			m.Update(cmd())
		}
	}
	key("tab")
	project := m.work.rows[m.work.index].Project
	n := len(m.work.rows)
	key("H")
	if len(m.work.rows) != n-1 || m.work.rows[m.work.index].Path == project.Path {
		t.Fatal("not hidden")
	}
	key("tab")
	key("tab")
	key("tab")
	if len(m.work.rows) != n-1 {
		t.Fatal("Projects lost visibility setting")
	}
	key("h")
	if len(m.work.rows) != n || !m.work.rows[m.work.index].Hidden || m.work.rows[m.work.index].Path != project.Path {
		t.Fatal("not revealed")
	}
	key("H")
	key("h")
	if len(m.work.rows) != n || m.work.rows[m.work.index].Hidden || m.hideProtected {
		t.Fatal("not restored")
	}
}

func TestProjectViewControls(t *testing.T) {
	m := stack()
	w := &m.work
	w.view.group = slices.Index(projectGroups[:], "none")
	w.view.order, w.view.descending = slices.Index(projectSorts[:], runningFirst), false
	m.tab = projectsTab
	a := project.Project{Name: "api", Path: "/a/team/api", Branch: "main", Pinned: true}
	b := project.Project{Name: "web", Path: "/a/team/web", Branch: "main", Ports: []int{80, 81}, RSS: model.Ptr(uint64(5))}
	c := project.Project{Name: "web", Path: "/b/team/web", Ports: []int{3000}, RSS: model.Ptr(uint64(10))}
	hidden := project.Project{Name: "hidden", Path: "/other/hidden", Hidden: true}
	w.replace([]project.Project{a, b, c, hidden})
	press := func(key string) {
		t.Helper()
		if cmd := m.workspaceKey(key); cmd != nil {
			t.Fatalf("%s invoked a command", key)
		}
	}
	press("down")
	for i := 0; i < 4; i++ {
		press("s")
	}
	press("S")
	if w.rows[0].Path != a.Path || w.rows[1].Path != b.Path || w.index != 1 || w.count != 3 {
		t.Fatal(w.rows, w.index)
	}
	press("s")
	if w.rows[0].Path != a.Path || w.rows[1].Path != c.Path || w.rows[2].Path != b.Path || w.index != 2 {
		t.Fatal(w.rows, w.index)
	}
	press("g")
	if len(w.rows) != 5 || w.rows[0].group != "/a/team" || w.rows[0].count != 2 || w.rows[3].group != "/b/team" || w.rows[3].count != 1 || w.rows[w.index].Path != b.Path {
		t.Fatal(w.rows)
	}
	press("left")
	press("f")
	if w.index != 0 || len(w.rows) != 3 || w.count != 3 || len(w.hiddenFolders) != 0 {
		t.Fatal(w.rows)
	}
	press("enter")
	if len(w.rows) != 5 || w.index != 0 {
		t.Fatal(w.rows)
	}
	press("down")
	press("down")
	b.RSS = model.Ptr(uint64(30))
	a.RSS = model.Ptr(uint64(80))
	w.replace([]project.Project{a, b, c, hidden})
	if w.rows[w.index].Path != b.Path || w.index != 2 {
		t.Fatal("selection changed during refresh", w.rows)
	}
	for _, widthLimit := range []int{46, 60, 80, 120} {
		m.w = widthLimit
		for _, line := range strings.Split(m.render(), "\n") {
			if width(line) != m.w {
				t.Fatal(line)
			}
		}
	}
	press("g")
	if w.rows[0].title() != "Idle" || w.rows[2].title() != "Running" || w.rows[2].count != 2 {
		t.Fatal(w.rows)
	}
	press("g")
	if w.rows[0].title() != "main" || w.rows[3].title() != "No branch" {
		t.Fatal(w.rows)
	}
	press("g")
	if w.rows[0].title() != "Local folders" {
		t.Fatal(w.rows)
	}
	press("g")
	if len(w.rows) != 3 || m.grouped || m.order != 0 {
		t.Fatal("project controls affected Ports")
	}
}

func TestHideFolderHeader(t *testing.T) {
	m := stack()
	m.ctx = context.Background()
	press := func(key string) {
		if cmd := m.key(tea.KeyPressMsg{Text: key}); cmd != nil {
			m.Update(cmd())
		}
	}
	press("tab")
	press("H") // a project remains independently hidden
	press("left")
	press("H")
	if len(m.work.rows) != 0 || len(m.work.hiddenFolders) != 1 {
		t.Fatal(m.work.rows)
	}
	press("tab")
	press("tab")
	press("tab")
	if len(m.work.rows) != 0 {
		t.Fatal("Projects revealed a hidden folder")
	}
	press("h")
	if len(m.work.rows) < 2 || !m.work.rows[0].header() || !m.work.rows[0].Hidden {
		t.Fatal(m.work.rows)
	}
	press("down")
	press("H")
	if !strings.Contains(m.notice, "Hidden by folder") || len(m.work.hiddenFolders) != 1 {
		t.Fatal(m.notice)
	}
	press("up")
	press("H")
	press("h")
	if len(m.work.hiddenFolders) != 0 || m.work.count != len(m.work.items)-1 {
		t.Fatal(m.work.rows)
	}
	press("g")
	press("left")
	press("H")
	if len(m.work.hiddenFolders) != 0 {
		t.Fatal("hid activity group")
	}
}

func TestProjectGitControls(t *testing.T) {
	m := stack()
	w := &m.work
	w.view.group = slices.Index(projectGroups[:], "none")
	m.tab = projectsTab
	w.replace([]project.Project{
		{Name: "local", Path: "/local", Ports: []int{1234}},
		{Name: "pending", Path: "/pending", Git: &project.Status{Pending: true}},
		{Name: "error", Path: "/error", Git: &project.Status{Error: "Unavailable"}},
		{Name: "clean", Path: "/clean", Git: &project.Status{Ahead: 3}, Pinned: true},
		{Name: "dirty", Path: "/dirty", Git: &project.Status{Changed: 12}},
		{Name: "conflict", Path: "/conflict", Git: &project.Status{Changed: 2, Conflicts: 1}},
		{Name: "hidden", Path: "/hidden", Hidden: true, Git: &project.Status{Changed: 10}},
	})
	if projectSorts[w.view.order] != "changes" || !w.view.descending {
		t.Fatal("expected changes descending by default")
	}
	m.workspaceKey("S")
	if w.rows[0].Name != "clean" || w.rows[2].Name != "dirty" {
		t.Fatal(w.rows)
	}
	m.workspaceKey("S")
	if w.rows[0].Name != "clean" || w.rows[1].Name != "dirty" || w.rows[2].Name != "conflict" {
		t.Fatal(w.rows)
	}
	for range len(projectGroups) - 1 {
		m.workspaceKey("g")
	}
	for i, title := range []string{"Clean", "Local folders", "Unavailable", "Not checked", "Changed", "Conflicts"} {
		if w.rows[2*i].title() != title {
			t.Fatal("descending Git headings with pinned group first", w.rows)
		}
	}
	w.view.order, w.view.descending = 0, false
	w.rebuild()
	for i, title := range []string{"Clean", "Conflicts", "Changed", "Not checked", "Unavailable", "Local folders"} {
		if w.rows[2*i].title() != title {
			t.Fatal(w.rows)
		}
	}
	m.workspaceKey("F")
	if w.count != 1 || w.rows[1].Name != "local" {
		t.Fatal(w.rows)
	}
	m.workspaceKey("F")
	if w.count != 2 || w.rows[1].Name != "conflict" || w.rows[3].Name != "dirty" || !strings.Contains(m.render(), "Checks incomplete") {
		t.Fatal(m.render())
	}
	m.workspaceKey("F")
	if w.count != 1 || w.rows[1].Name != "clean" {
		t.Fatal(w.rows)
	}
	m.workspaceKey("F")
	if w.count != 6 {
		t.Fatal(w.rows)
	}
}

func TestGitInspection(t *testing.T) {
	m := stack()
	m.ctx = context.Background()
	m.Update(m.openTab(projectsTab)())
	if cmd := m.workspaceKey("d"); cmd != nil {
		m.Update(cmd())
	} else {
		t.Fatal("no detail request")
	}
	for _, text := range []string{"Git details", "Improve project discovery", "README.md", "+70 −20", "2h ago"} {
		if !strings.Contains(m.render(), text) {
			t.Fatal(text, m.render())
		}
	}
	m.h = 10
	m.workspaceKey("pgdown")
	if !strings.Contains(m.render(), "OverviewTests.swift") {
		t.Fatal(m.render())
	}
	m.workspaceKey("esc")
	if m.tab != projectsTab || m.work.inspection.open || m.workspaceKey("d") != nil {
		t.Fatal("did not reuse details")
	}
	m.workspaceKey("r")
	if m.work.inspection != nil {
		t.Fatal("refresh did not clear cache")
	}
}
func TestProjectFolderOrderIndependentOfRows(t *testing.T) {
	w := workspaceState{}
	w.view.order = slices.Index(projectSorts[:], "name")
	w.replace([]project.Project{
		{Name: "api", Path: "/kit10/api", Ports: []int{3000}},
		{Name: "web", Path: "/kit2/web", Ports: []int{5173, 5174}},
		{Name: "worker", Path: "/kit2/worker"},
	})
	if w.rows[0].group != "/kit2" || w.rows[1].Name != "web" {
		t.Fatal(w.rows)
	}
	w.view.order = slices.Index(projectSorts[:], "ports")
	w.rebuild()
	if w.rows[0].group != "/kit2" || w.rows[1].Name != "worker" {
		t.Fatal(w.rows)
	}
	w.view.descending = true
	w.rebuild()
	if w.rows[0].group != "/kit10" || w.rows[3].Name != "web" {
		t.Fatal(w.rows)
	}
}

func TestActivitySort(t *testing.T) {
	w := workspaceState{}
	w.view.group = slices.Index(projectGroups[:], "none")
	for projectSorts[w.view.order] != "last activity" {
		w.view.order++
	}
	w.replace([]project.Project{
		{Name: "a", Path: "/local"},
		{Name: "b", Path: "/recent", Git: &project.Status{Latest: &project.Commit{Timestamp: 100}}},
		{Name: "c", Path: "/old", Git: &project.Status{Latest: &project.Commit{Timestamp: 50}}},
	})
	if w.rows[0].Name != "c" || w.rows[2].Name != "a" {
		t.Fatal(w.rows)
	}
	w.view.descending = true
	w.rebuild()
	if w.rows[0].Name != "b" || w.rows[2].Name != "a" {
		t.Fatal(w.rows)
	}
}

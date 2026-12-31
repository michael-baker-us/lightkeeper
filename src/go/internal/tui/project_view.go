package tui

import (
	"cmp"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"lightkeeper/internal/project"
)

var projectSorts = [...]string{"priority", "name", "folder", "branch", "ports", "memory", "changes", "last activity"}
var projectGroups = [...]string{"none", "folder", "activity", "branch", "Git status"}
var projectFilters = [...]string{"All", "Running", "Changed", "Pinned"}
var gitGroups = [...]string{"Conflicts", "Changed", "Clean", "Not checked", "Unavailable", "Local folders"}

func checked(g *project.Status) bool {
	return g != nil && !g.Pending && g.Error == ""
}

func hasActivity(g *project.Status) bool { return checked(g) && g.Latest != nil }

func gitGroup(g *project.Status) string {
	switch {
	case g == nil:
		return "Local folders"
	case g.Pending:
		return "Not checked"
	case g.Error != "":
		return "Unavailable"
	case g.Conflicts > 0:
		return "Conflicts"
	case g.Changed > 0:
		return "Changed"
	default:
		return "Clean"
	}
}

func (v projectView) allows(p project.Project) bool {
	switch projectFilters[v.filter] {
	case "Running":
		return len(p.Ports) > 0
	case "Changed":
		return checked(p.Git) && p.Git.Changed > 0
	case "Pinned":
		return p.Pinned
	default:
		return true
	}
}

type projectView struct {
	filter, order, group int
	descending           bool
	closed               map[string]bool
}

// A folder header can be hidden, but only a project can select a listener.
type workspaceRow struct {
	project.Project
	group string
	count int
}

func (r workspaceRow) header() bool { return r.count > 0 }

func (r workspaceRow) title() string {
	if r.group == "" {
		return "No branch"
	}
	if home, err := os.UserHomeDir(); err == nil && (r.group == home || strings.HasPrefix(r.group, home+"/")) {
		return "~" + strings.TrimPrefix(r.group, home)
	}
	return r.group
}

func (v projectView) key(p project.Project) string {
	switch projectGroups[v.group] {
	case "folder":
		return filepath.Dir(p.Path)
	case "activity":
		if len(p.Ports) > 0 {
			return "Running"
		}
		return "Idle"
	case "branch":
		return p.Branch
	case "Git status":
		return gitGroup(p.Git)
	}
	return ""
}

func priority(p project.Project) int {
	if p.Pinned {
		return 0
	}
	if len(p.Ports) > 0 {
		return 1
	}
	return 2
}

func compareText(a, b string) int {
	return cmp.Or(strings.Compare(strings.ToLower(a), strings.ToLower(b)), strings.Compare(a, b))
}

func (v projectView) compare(a, b workspaceRow) int {
	field, group := projectSorts[v.order], projectGroups[v.group]
	if a.group != b.group {
		if group == "Git status" {
			return cmp.Compare(slices.Index(gitGroups[:], a.group), slices.Index(gitGroups[:], b.group))
		}
		if group == "activity" {
			return strings.Compare(b.group, a.group)
		}
		if a.group == "" {
			return 1
		}
		if b.group == "" {
			return -1
		}
		if v.descending && field == group {
			return compareText(b.group, a.group)
		}
		return compareText(a.group, b.group)
	}
	if field == "last activity" && hasActivity(a.Git) != hasActivity(b.Git) {
		if hasActivity(a.Git) {
			return -1
		}
		return 1
	}
	if field == "changes" && checked(a.Git) != checked(b.Git) {
		if checked(a.Git) {
			return -1
		}
		return 1
	}
	if field == "memory" && (a.RSS == nil) != (b.RSS == nil) {
		if a.RSS == nil {
			return 1
		}
		return -1
	}
	if field == "branch" && (a.Branch == "") != (b.Branch == "") {
		if a.Branch == "" {
			return 1
		}
		return -1
	}
	if v.descending {
		a, b = b, a
	}
	order := 0
	switch field {
	case "priority":
		order = cmp.Compare(priority(a.Project), priority(b.Project))
	case "folder":
		order = compareText(filepath.Dir(a.Path), filepath.Dir(b.Path))
	case "branch":
		order = compareText(a.Branch, b.Branch)
	case "ports":
		order = cmp.Compare(len(a.Ports), len(b.Ports))
	case "last activity":
		if hasActivity(a.Git) {
			order = cmp.Compare(a.Git.Latest.Timestamp, b.Git.Latest.Timestamp)
		}
	case "changes":
		if checked(a.Git) {
			order = cmp.Compare(a.Git.Changed, b.Git.Changed)
		}
	case "memory":
		if a.RSS != nil {
			order = cmp.Compare(*a.RSS, *b.RSS)
		}
	}
	if order != 0 {
		return order
	}
	return cmp.Or(compareText(a.Name, b.Name), strings.Compare(a.Path, b.Path))
}

// Rebuild only after a new snapshot or user action, never on a clock tick.
func (w *workspaceState) rebuild() {
	v := w.view
	w.incomplete = false
	rows := make([]workspaceRow, 0, len(w.items))
	for _, p := range w.items {
		if p.Hidden && !w.showHidden {
			continue
		}
		if p.Git != nil && !checked(p.Git) {
			w.incomplete = true
		}
		if v.allows(p) {
			rows = append(rows, workspaceRow{Project: p, group: v.key(p)})
		}
	}
	w.count = len(rows)
	if v.order != 0 || v.descending || v.group != 0 {
		slices.SortFunc(rows, v.compare)
	}
	if v.group == 0 {
		w.rows = rows
		return
	}
	w.rows = make([]workspaceRow, 0, len(rows))
	for len(rows) > 0 {
		key := rows[0].group
		n := 1
		for n < len(rows) && rows[n].group == key {
			n++
		}
		header := workspaceRow{group: key, count: n}
		header.Hidden = projectGroups[v.group] == "folder" && project.HiddenByFolder(key, w.hiddenFolders) != ""
		w.rows = append(w.rows, header)
		if !v.closed[key] {
			w.rows = append(w.rows, rows[:n]...)
		}
		rows = rows[n:]
	}
}

func (w *workspaceState) replace(items []project.Project) {
	var selected workspaceRow
	if w.index < len(w.rows) {
		selected = w.rows[w.index]
	}
	w.items = items
	w.rebuild()
	w.index = max(0, min(w.index, len(w.rows)-1))
	for i, p := range w.rows {
		if p.Path != "" && p.Path == selected.Path || p.header() && selected.header() && p.group == selected.group {
			w.index = i
			break
		}
	}
}

func (w *workspaceState) foldGroup(group string, closed bool) {
	if w.view.closed == nil {
		w.view.closed = map[string]bool{}
	}
	w.view.closed[group] = closed
	w.rebuild()
	for i, r := range w.rows {
		if r.header() && r.group == group {
			w.index = i
			return
		}
	}
}

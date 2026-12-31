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
var projectGroups = [...]string{"folder", "activity", "branch", "Git status", "none"}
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

func (v projectView) matches(p project.Project) bool {
	q := strings.ToLower(strings.TrimSpace(v.query))
	if q == "" {
		return true
	}
	fields := []string{p.Name, p.Path, p.Branch, p.PortList()}
	if g := p.Git; g != nil {
		fields = append(fields, g.Upstream, g.Summary())
		if g.Latest != nil {
			fields = append(fields, g.Latest.Subject, g.Latest.Author)
		}
	}
	for _, s := range fields {
		if strings.Contains(strings.ToLower(s), q) {
			return true
		}
	}
	return false
}

func (v projectView) grouped() bool             { return projectGroups[v.group] != "none" }
func (v projectView) foldKey(key string) string { return projectGroups[v.group] + "\x00" + key }
func (v projectView) open(key string) bool      { return v.folds.open(v.foldKey(key)) }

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
	folds                groupState
	query                string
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

func compareText(a, b string) int {
	return cmp.Or(strings.Compare(strings.ToLower(a), strings.ToLower(b)), strings.Compare(a, b))
}

func (v projectView) compare(a, b workspaceRow) int {
	if order := comparePins(a.Pinned, b.Pinned); order != 0 {
		return order
	}
	field := projectSorts[v.order]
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
		if len(a.Ports) == 0 && len(b.Ports) > 0 {
			return 1
		}
		if len(a.Ports) > 0 && len(b.Ports) == 0 {
			return -1
		}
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
		if p.Hidden && !w.showHidden || !v.matches(p) {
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
	slices.SortFunc(rows, v.compare)
	if !v.grouped() {
		w.rows = rows
		return
	}
	// A section follows the first project for an explicit sort. Priority
	// uses the domain order for Git status and activity, like the Mac views.
	groups := make(map[string][]workspaceRow)
	var ids []string
	for _, row := range rows {
		if len(groups[row.group]) == 0 {
			ids = append(ids, row.group)
		}
		groups[row.group] = append(groups[row.group], row)
	}
	if v.order == 0 {
		slices.SortFunc(ids, func(a, b string) int {
			if order := comparePins(groups[a][0].Pinned, groups[b][0].Pinned); order != 0 {
				return order
			}
			if a == b {
				return 0
			}
			if a == "" {
				return 1
			}
			if b == "" {
				return -1
			}
			if v.descending {
				a, b = b, a
			}
			switch projectGroups[v.group] {
			case "Git status":
				return cmp.Compare(slices.Index(gitGroups[:], a), slices.Index(gitGroups[:], b))
			case "activity":
				return strings.Compare(b, a)
			}
			return compareText(a, b)
		})
	}
	w.rows = make([]workspaceRow, 0, len(rows)+len(ids))
	for _, key := range ids {
		header := workspaceRow{group: key, count: len(groups[key])}
		header.Pinned = groups[key][0].Pinned
		header.Hidden = projectGroups[v.group] == "folder" && project.HiddenByFolder(key, w.hiddenFolders) != ""
		w.rows = append(w.rows, header)
		if v.open(key) {
			w.rows = append(w.rows, groups[key]...)
		}
	}
}

// Start on a project so Enter and Git details work immediately. Keep a
// hidden folder selected when revealing it so H can restore the folder.
func (w *workspaceState) selectFirst() {
	w.index = 0
	if len(w.rows) > 1 && w.rows[0].header() && !w.rows[0].Hidden && !w.rows[1].header() {
		w.index = 1
	}
}

func (w *workspaceState) replace(items []project.Project) {
	var selected workspaceRow
	if w.index < len(w.rows) {
		selected = w.rows[w.index]
	}
	w.items = items
	w.rebuild()
	if selected.Path == "" && !selected.header() {
		w.selectFirst()
		return
	}
	w.index = max(0, min(w.index, len(w.rows)-1))
	for i, p := range w.rows {
		if p.header() && selected.Path != "" && p.group == w.view.key(selected.Project) {
			w.index = i
		}
		if p.Path != "" && p.Path == selected.Path || p.header() && selected.header() && p.group == selected.group {
			w.index = i
			break
		}
	}
}

func (w *workspaceState) foldGroup(group string, closed bool) {
	w.view.folds.set(w.view.foldKey(group), !closed)
	w.rebuild()
	for i, r := range w.rows {
		if r.header() && r.group == group {
			w.index = i
			return
		}
	}
}

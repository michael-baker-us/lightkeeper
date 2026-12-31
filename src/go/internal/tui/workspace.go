package tui

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"time"

	tea "charm.land/bubbletea/v2"

	"lightkeeper/internal/project"
	"lightkeeper/internal/transport"
)

type workspaceState struct {
	inspection         *gitInspection
	index, count       int
	active, incomplete bool
	view               projectView
	rows               []workspaceRow
	busy               bool
	showHidden         bool
	hiddenFolders      []string
	items              []project.Project
	hidden             []string
	updated            time.Time
	err                string
}
type visibilityResult struct{ err error }
type workspaceResult struct {
	workspace project.Workspace
	err       error
}

func (m *state) readWorkspace() tea.Cmd { return m.loadWorkspace(false) }
func (m *state) loadWorkspace(rescan bool) tea.Cmd {
	if m.work.busy || m.s.Schema == 0 {
		return nil
	}
	m.work.busy = true
	m.work.inspection = nil
	ctx, s, reveal := m.ctx, m.list, m.work.showHidden
	return func() tea.Msg {
		if rescan && s.Source != "demo" {
			if _, err := project.Index(ctx, transport.Home(), true); err != nil {
				return workspaceResult{err: err}
			}
		}
		wk, err := project.LoadWorkspace(ctx, s, transport.Home(), true, reveal)
		return workspaceResult{workspace: wk, err: err}
	}
}

func (m *state) workspaceKey(key string) tea.Cmd {
	work := &m.work
	items := work.rows
	if d := work.inspection; d != nil && d.open && key != "q" {
		switch key {
		case "esc", "d":
			d.open = false
		case "tab":
			d.open = false
			work.active = false
		case "down", "j":
			d.scroll(1, m.h)
		case "up", "k":
			d.scroll(-1, m.h)
		case "pgdown":
			d.scroll(m.h-5, m.h)
		case "pgup":
			d.scroll(5-m.h, m.h)
		case "r":
			return m.readWorkspace()
		}
		return nil
	}
	switch key {
	case "d":
		if !work.busy && work.index < len(items) && checked(items[work.index].Git) {
			return m.inspectProject(items[work.index].Project)
		}
	case "q":
		return tea.Quit
	case "F":
		work.view.filter = (work.view.filter + 1) % len(projectFilters)
		work.view.closed = nil
		work.index = 0
		work.rebuild()
	case "s", "S", "g":
		switch key {
		case "s":
			work.view.order = (work.view.order + 1) % len(projectSorts)
		case "S":
			work.view.descending = !work.view.descending
		case "g":
			work.view.group = (work.view.group + 1) % len(projectGroups)
			work.view.closed = nil
		}
		work.replace(work.items)
	case "left", "right":
		if work.view.group != 0 && work.index < len(items) && (key == "left" || items[work.index].header()) {
			work.foldGroup(items[work.index].group, key == "left")
		}
	case "esc":
		work.active = false
	case "tab":
		work.active = !work.active
		work.index = 0
		work.rebuild()
		if work.active {
			return m.readWorkspace()
		}
	case "h":
		if work.busy {
			return nil
		}
		work.showHidden = !work.showHidden
		work.view.closed = nil
		work.rebuild()
		work.index = 0
		if work.showHidden {
			return m.readWorkspace()
		}
	case "H":
		if !work.busy && work.index < len(items) {
			return m.toggleWorkspaceVisibility(items[work.index])
		}
	case "R":
		return m.loadWorkspace(true)
	case "r":
		return m.readWorkspace()
	case "up", "k":
		work.index = max(0, work.index-1)
	case "down", "j":
		work.index = max(0, min(len(items)-1, work.index+1))
	case "enter", "t", "v", "f":
		if work.index >= len(items) {
			return nil
		}
		row := items[work.index]
		if row.header() {
			if key == "enter" {
				work.foldGroup(row.group, !work.view.closed[row.group])
			}
			return nil
		}
		dir := row.Path
		if key != "enter" {
			if m.sim != nil || m.status == "STALE" {
				m.feedback("Opening folders requires a current local scan")
				return nil
			}
			return openFolder(m.ctx, dir, key)
		}
		// Match the actual worktree again in the current scan. Do not
		// select a replacement listener by port number alone.
		for _, r := range Rows(m.list, "", m.order) {
			if project.Root(r.Target) == dir {
				m.query = ""
				if m.grouped {
					if m.expanded == nil {
						m.expanded = map[string]bool{}
					}
					m.expanded[r.groupKey()] = true
				}
				m.filter()
				m.selectRow(r.key())
				work.active = false
				return nil
			}
		}
		m.feedback("No visible ports in this project")
	}
	return nil
}

func (w *workspaceState) demoVisibility(items []project.Project) {
	for i, p := range items {
		items[i].Hidden = slices.Contains(w.hidden, p.Path) || project.HiddenByFolder(p.Path, w.hiddenFolders) != ""
	}
}

// A child must never silently unhide siblings covered by the same folder.
func (w workspaceState) inheritedFolder(row workspaceRow) string {
	path := row.Path
	if row.header() {
		path = row.group
	}
	folder := project.HiddenByFolder(path, w.hiddenFolders)
	if row.header() && folder == path {
		return ""
	}
	return folder
}

func (m *state) toggleWorkspaceVisibility(row workspaceRow) tea.Cmd {
	work := &m.work
	path, paths, edit := row.Path, &work.hidden, project.Hide
	if row.header() {
		if projectGroups[work.view.group] != "folder" {
			return nil
		}
		path, paths, edit = row.group, &work.hiddenFolders, project.HideFolder
	}
	if parent := work.inheritedFolder(row); parent != "" {
		m.feedback("Hidden by folder · " + parent)
		return nil
	}
	i := slices.Index(*paths, path)
	if m.sim != nil {
		if i >= 0 {
			*paths = slices.Delete(*paths, i, i+1)
		} else {
			*paths = append(*paths, path)
		}
		work.demoVisibility(work.items)
		work.replace(work.items)
		return nil
	}
	work.busy = true
	return func() tea.Msg {
		_, err := edit(transport.Home(), path, i < 0)
		return visibilityResult{err}
	}
}

func openFolder(ctx context.Context, path, key string) tea.Cmd {
	return func() tea.Msg {
		info, err := os.Stat(path)
		if !filepath.IsAbs(path) || err != nil || !info.IsDir() {
			return actionResult("Directory unavailable")
		}
		args := []string{"-R", path}
		app := "Finder"
		switch key {
		case "v":
			args = []string{"-b", "com.microsoft.VSCode", path}
			app = "VS Code"
		case "t":
			args = []string{"-b", "com.apple.Terminal", path}
			app = "Terminal"
		}
		ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
		defer cancel()
		if exec.CommandContext(ctx, "/usr/bin/open", args...).Run() != nil {
			return actionResult("Could not open " + app)
		}
		return actionResult("Opened in " + app)
	}
}

func (m *state) workspaceLines() []string {
	work, w := m.work, m.w
	if d := work.inspection; d != nil && d.open {
		return m.gitLines(d)
	}
	items := work.rows
	filter := projectFilters[work.view.filter]
	title := fmt.Sprintf("Projects · %s %d", filter, work.count)
	dir := "↑"
	if work.view.descending {
		dir = "↓"
	}
	label := projectSorts[work.view.order] + dir
	if work.view.group != 0 {
		group := projectGroups[work.view.group]
		if width(title+label+group)+11 > w {
			label = group
		} else {
			label += " · " + group
		}
	}
	if work.busy {
		label = "Checking…"
	} else if filter == "Changed" && work.incomplete {
		label = "Checks incomplete"
	} else if !work.updated.IsZero() && width(title+label)+28 <= w {
		label += "  updated " + work.updated.Format("15:04:05")
	}
	lines := []string{m.top(title, label, w)}
	name := min(26, (w-6)/3)
	branch := min(29, (w-6)/4)
	if w < 70 {
		branch = 0
	}
	column := w - 6 - name - branch - 15
	lines = append(lines, m.box(m.c("  "+pad("PROJECT", name)+pad("BRANCH", branch)+pad("STATUS", 15)+"PORTS", dim), w))
	n := max(1, m.h-11)
	start := min(max(0, work.index-n/2), max(0, len(items)-n))
	for i := start; i < min(len(items), start+n); i++ {
		p := items[i]
		mark, back := "  ", bg
		if work.index == i {
			mark, back = "› ", sel
		}
		if p.header() {
			arrow := "▾ "
			if work.view.closed[p.group] {
				arrow = "▸ "
			}
			if p.Hidden {
				arrow += "~ "
			}
			summary := fmt.Sprintf(" %d projects", p.count)
			if p.count == 1 {
				summary = " 1 project"
			}
			lines = append(lines, m.box(m.paint.style(mark+arrow+pad(p.title(), w-6-width(arrow+summary))+summary, cyan, back, true), w))
			continue
		}
		label, col := "Local folder", dim
		if g := p.Git; g != nil {
			label, col = g.Summary(), mint
			if g.Changed > 0 {
				col = gold
			}
			if g.Error != "" || g.Pending {
				col = dim
			}
			if g.Conflicts > 0 {
				col = red
			}
		}
		if p.Hidden {
			p.Name = "~ " + p.Name
		} else if p.Pinned {
			p.Name = "* " + p.Name
		}
		cell := func(v, color string, width int) string {
			if width == 0 {
				return ""
			}
			return m.paint.style(pad(v, width-1)+" ", color, back, i == work.index)
		}
		lines = append(lines, m.box(m.paint.style(mark, cyan, back, true)+cell(p.Name, fg, name)+cell(p.Branch, purple, branch)+cell(label, col, 15)+cell(p.PortList(), cyan, column), w))
	}
	if len(items) == 0 {
		label := "No projects · use lightkeeper pin PATH"
		if filter != "All" {
			label = "No " + filter + " projects · F switches filter"
			if filter == "Changed" {
				label = "No local changes · F switches filter"
				if work.incomplete {
					label = "Some checks failed · r retries"
				}
			}
		} else if !work.showHidden && slices.ContainsFunc(work.items, func(p project.Project) bool { return p.Hidden }) {
			label = "No visible projects · h shows hidden"
		}
		if work.busy {
			label = "Reading local worktrees…"
		}
		if work.err != "" {
			label = work.err
		}
		lines = append(lines, m.box(m.c(label, dim), w))
	}
	lines = append(lines, m.bottom(w))
	if work.index < len(items) && items[work.index].header() {
		lines = append(lines, m.c(" "+items[work.index].title(), fg), m.c(" ← collapse  → expand", dim))
	} else if work.index < len(items) {
		p := items[work.index]
		lines = append(lines, m.c(" "+p.Path, fg))
		unit := "processes"
		if p.Processes == 1 {
			unit = "process"
		}
		info := fmt.Sprintf("%d %s · %s", p.Processes, unit, p.Memory())
		if p.Branch != "" {
			info = p.Branch + " · " + info
		}
		lines = append(lines, m.c(" "+info, dim))
		if g := p.Git; g != nil && m.h >= 11 {
			detail := g.Summary() + " · r retries"
			if checked(g) {
				upstream := g.Sync()
				counts := fmt.Sprintf("%d staged · %d modified · %d untracked", g.Staged, g.Modified, g.Untracked)
				if g.Conflicts > 0 {
					counts = fmt.Sprintf("%d conflicted · ", g.Conflicts) + counts
				}
				if width(upstream+counts)+4 > w {
					counts = fmt.Sprintf("%d staged %d mod %d new", g.Staged, g.Modified, g.Untracked)
				}
				detail = counts + " · " + upstream
			} else if g.Pending {
				detail = "Git not checked · r refreshes"
			}
			lines = append(lines, m.c(" "+detail, dim))
			if c := g.Latest; c != nil && m.h >= 12 {
				lines = append(lines, m.c(" "+c.Hash+"  "+c.Age(m.now)+" · "+c.Author+" · "+c.Subject, cyan))
			}
		}
	}
	for len(lines) < m.h-4 {
		lines = append(lines, "")
	}
	note := " f Finder   t Terminal   v VS Code"
	if m.sim != nil {
		note = " Demo · synthetic projects"
	}
	options := " F filter  s sort  S direction  g group"
	if work.view.group != 0 && w >= 49 {
		options += "  ←→ fold"
	}
	if width(options+note)+2 <= w && !(work.index < len(items) && items[work.index].header()) {
		note = options + "  " + note
	} else {
		note = options
	}
	if work.err != "" {
		note = " " + work.err
	} else if m.notice != "" && m.now.Before(m.until) {
		note = " " + m.notice
	}
	toggle, action := "show hidden", "hide"
	if work.showHidden {
		toggle = "hide again"
	}
	if work.index < len(items) && items[work.index].Hidden {
		action = "unhide"
	}
	commands := " ↑↓ move  Enter ports  H " + action + "  r refresh  R rescan"
	if w < 55 {
		commands = " ↑↓  Enter ports  H " + action + "  r refresh  R scan"
	}
	if work.index < len(items) && items[work.index].header() {
		commands = " ↑↓ move  Enter fold  r refresh  R rescan"
		if projectGroups[work.view.group] == "folder" {
			commands = " ↑↓ move  Enter fold  H " + action + " folder"
			if w >= 60 {
				commands += "  r refresh  R rescan"
			}
		}
	}
	if work.index < len(items) && items[work.index].Hidden && work.inheritedFolder(items[work.index]) != "" {
		commands = " ↑↓ move  H why hidden  r refresh"
	}
	back := "Tab ports  Esc back  q quit"
	if work.index < len(items) && checked(items[work.index].Git) {
		back = "d details  Tab ports  q quit"
		if w >= 58 {
			back = "d Git details  Tab ports  Esc back  q quit"
		}
	}
	return append(lines, m.c(note, dim), m.c(commands, cyan), m.c(" h "+toggle+"  "+back, cyan))
}

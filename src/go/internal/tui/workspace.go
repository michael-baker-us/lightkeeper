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
	inspection    *gitInspection
	measuring     string
	sizes         map[string]string
	index, count  int
	incomplete    bool
	query         string
	view          projectView
	rows          []workspaceRow
	busy          bool
	showHidden    bool
	demoPins      map[string]bool
	hiddenFolders []string
	items         []project.Project
	hidden        []string
	updated       time.Time
	err           string
}

func newWorkspaceState() workspaceState {
	return workspaceState{view: projectView{
		order: slices.Index(projectSorts[:], "changes"), descending: true,
	}}
}

type sizeResult struct {
	path string
	size project.FolderSize
	err  error
}

func (m *state) measureProject(path string) tea.Cmd {
	if m.work.measuring != "" {
		m.feedback("Already measuring a project")
		return nil
	}
	m.work.measuring = path
	ctx, demo := m.ctx, m.sim != nil
	return func() tea.Msg {
		if demo {
			return sizeResult{path: path, size: project.FolderSize{Bytes: 273000000, Files: 3246}}
		}
		size, err := project.MeasureFolder(ctx, path)
		return sizeResult{path, size, err}
	}
}

type projectChangeResult struct{ err error }
type workspaceResult struct {
	workspace project.Workspace
	err       error
}

func (m *state) readWorkspace() tea.Cmd { return m.loadWorkspace(false) }
func (m *state) loadWorkspace(rescan bool) tea.Cmd {
	if m.work.busy {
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
	case "z":
		if work.index < len(items) && !items[work.index].header() {
			return m.measureProject(items[work.index].Path)
		}
		m.feedback("Select a project to measure its folder")
	case "d":
		if !work.busy && work.index < len(items) && checked(items[work.index].Git) {
			return m.inspectProject(items[work.index].Project)
		}
	case "q":
		return tea.Quit
	case "F":
		work.view.filter = (work.view.filter + 1) % len(projectFilters)
		work.rebuild()
		if work.view.filter != 0 {
			m.revealMatches()
		}
		work.selectFirst()
	case "s", "S", "g":
		switch key {
		case "s":
			work.view.order = nextSort(projectSorts[:], work.view.order, projectGroups[work.view.group])
		case "S":
			work.view.descending = !work.view.descending
		case "g":
			work.view.group = (work.view.group + 1) % len(projectGroups)
		}
		work.replace(work.items)
	case "left", "right":
		if work.view.grouped() && work.index < len(items) && (key == "left" || items[work.index].header()) {
			work.foldGroup(items[work.index].group, key == "left")
		}
	case "esc":
		if work.query != "" || work.view.filter != 0 {
			work.query = ""
			work.view.filter = 0
			m.updateResults()
		} else {
			return m.openTab(portsTab)
		}
	case "h":
		if work.busy {
			return nil
		}
		work.showHidden = !work.showHidden
		if work.showHidden {
			work.view.filter = 0
		}
		work.rebuild()
		if work.showHidden {
			m.revealMatches()
		}
		work.selectFirst()
		if work.showHidden {
			return m.readWorkspace()
		}
	case "H":
		if m.readOnly {
			m.feedback("Read only · visibility changes disabled")
			return nil
		}
		if !work.busy && work.index < len(items) {
			return m.toggleWorkspaceVisibility(items[work.index])
		}
	case "R":
		return m.loadWorkspace(true)
	case "r":
		return m.readWorkspace()
	case "up", "k":
		if len(items) > 0 {
			work.index = (work.index + len(items) - 1) % len(items)
		}
	case "down", "j":
		if len(items) > 0 {
			work.index = (work.index + 1) % len(items)
		}
	case "enter", "t", "v", "f":
		if work.index >= len(items) {
			return nil
		}
		row := items[work.index]
		if row.header() {
			if key == "enter" {
				work.foldGroup(row.group, work.view.open(row.group))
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
		all := m.portView
		all.filterIndex = 0
		for _, r := range all.rows(m.list, "") {
			if project.Root(r.Target) == dir {
				m.query = ""
				m.filterIndex = 0
				if m.grouped {
					m.folds.set(r.groupKey(), true)
				}
				m.filter()
				m.selectRow(r.key())
				return m.openTab(portsTab)
			}
		}
		m.feedback("No visible ports in this project")
	}
	return nil
}

func (w *workspaceState) applyDemoPreferences(items []project.Project) {
	for i, p := range items {
		if pinned, ok := w.demoPins[p.Path]; ok {
			items[i].Pinned = pinned
		}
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
		work.applyDemoPreferences(work.items)
		work.replace(work.items)
		return nil
	}
	work.busy = true
	return func() tea.Msg {
		_, err := edit(transport.Home(), path, i < 0)
		return projectChangeResult{err}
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
	group := projectGroups[work.view.group]
	order := activeSort(projectSorts[:], work.view.order, group)
	if order == runningFirst && work.view.descending {
		order = "idle first"
	}
	order += sortArrow(work.view.descending)
	base := fmt.Sprintf("Projects · %s %d", filterLabel(filter), work.count)
	status := ""
	if work.busy {
		status = "Checking…"
	} else if filter == "Changed" && work.incomplete {
		status = "Checks incomplete"
	} else if !work.updated.IsZero() && width(base+work.view.query+group+order)+37 <= w {
		order += "  checked " + work.updated.Format("15:04:05")
	}
	lines := []string{m.viewTop(base, group, work.view.query, order, status)}
	name := min(26, (w-6)/3)
	branch := min(29, (w-6)/4)
	if w < 70 {
		branch = 0
	}
	activity := 0
	if w >= 80 {
		activity = 15
		name = min(26, (w-6-activity)/3)
		branch = min(29, (w-6-activity)/4)
	}
	column := w - 6 - name - branch - 15 - activity
	lines = append(lines, m.box(m.c("  "+pad("PROJECT", name)+pad("BRANCH", branch)+pad("STATUS", 15)+pad("ACTIVITY", activity)+"PORTS", dim), w))
	n := max(1, m.h-11)
	start := min(max(0, work.index-n/2), max(0, len(items)-n))
	for i := start; i < min(len(items), start+n); i++ {
		p := items[i]
		mark, back := "  ", bg
		if work.index == i {
			mark, back = "› ", sel
		}
		if p.header() {
			arrow := groupPrefix(work.view.open(p.group), p.Pinned)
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
		stamp := ""
		if g := p.Git; g != nil {
			if g.LastEdit != nil && (projectSorts[work.view.order] != "last activity" || g.Latest == nil) {
				stamp = "Edited " + project.Age(*g.LastEdit, m.now)
			} else if g.Latest != nil {
				stamp = "Commit " + g.Latest.Age(m.now)
			}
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
		}
		if p.Pinned {
			p.Name = "★ " + p.Name
		}
		cell := func(v, color string, width int) string {
			if width == 0 {
				return ""
			}
			return m.paint.style(pad(v, width-1)+" ", color, back, i == work.index)
		}
		lines = append(lines, m.box(m.paint.style(mark, cyan, back, true)+cell(p.Name, fg, name)+cell(p.Branch, purple, branch)+cell(label, col, 15)+cell(stamp, dim, activity)+cell(p.PortList(), cyan, column), w))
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
		if work.view.query != "" {
			label = "No matching projects · Esc clears filters"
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
		path := p.Path
		size := work.sizes[p.Path]
		if work.measuring == p.Path {
			size = "Measuring…"
		}
		if size != "" {
			path = "Size " + size + " · " + path
		}
		lines = append(lines, m.c(" "+path, fg))
		unit := "processes"
		if p.Processes == 1 {
			unit = "process"
		}
		info := fmt.Sprintf("%d %s · %s", p.Processes, unit, p.Memory())
		if p.Branch != "" {
			info = p.Branch + " · " + info
		}
		if p.Git != nil && p.Git.LastEdit != nil {
			stamp := "Edited " + time.Unix(*p.Git.LastEdit, 0).In(m.now.Location()).Format("2006-01-02 15:04")
			if width(info+stamp)+4 <= w {
				info += " · " + stamp
			} else if activity == 0 {
				info = "Edited " + project.Age(*p.Git.LastEdit, m.now) + " · " + info
			}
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
	note := " f Finder   t Terminal   v VS Code"
	if m.sim != nil {
		note = " Demo · synthetic projects"
	}
	options := " / find  F filter  s sort  S reverse  g group"
	if work.view.grouped() && w >= 55 {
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
	} else if progress := m.stopProgress(); progress != "" {
		note = " " + progress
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
	if len(items) == 0 {
		commands = " r refresh  R rescan  Esc clear filters"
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
	back := "Tab files  ? help  q quit"
	if work.index < len(items) && checked(items[work.index].Git) {
		back = "d details  Tab files  q quit"
		if w >= 58 {
			back = "d Git details  Tab files  ? help  q quit"
		}
	}
	if m.readOnly {
		commands = " ↑↓ move  Enter open  r refresh  R rescan"
	}
	if work.index < len(items) && !items[work.index].header() && width(commands)+8 <= w {
		commands += "  z size"
	}
	if width(" h "+toggle+"  "+back) > w {
		back = "Tab files  ? help  q quit"
	}
	return m.listFooter(lines, note, commands, " h "+toggle+"  "+back)
}

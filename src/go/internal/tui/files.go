package tui

import (
	"cmp"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"lightkeeper/internal/model"
	"lightkeeper/internal/project"
	"lightkeeper/internal/transport"
)

var fileSorts = [...]string{"name", "folder", "tool", "source", "modified", "size"}
var fileGroups = [...]string{"tool", "source", "none", "folder"}
var fileFilters = [...]string{"All", "Configs", "AI Tools", "Detected", "Added", "Pinned"}

type fileState struct {
	items                              []project.DeveloperFile
	rows                               []fileRow
	index, count, filter, order, group int
	descending, busy                   bool
	query, search, err                 string
	folds                              groupState
}

type fileRow struct {
	project.DeveloperFile
	group string
	count int
}

func (r fileRow) header() bool { return r.count > 0 }

type fileResult struct {
	items []project.DeveloperFile
	err   error
}

// Only look up paths on entry and explicit refresh. A demo must not probe
// the real home folder or open its files.
func (m *state) readFiles() tea.Cmd {
	if m.files.busy {
		return nil
	}
	if m.sim != nil && m.files.items != nil {
		m.files.rebuild()
		return nil
	}
	m.files.busy = true
	demo, now := m.sim != nil, m.now
	return func() tea.Msg {
		if demo {
			items := []project.DeveloperFile{
				{Path: "/Users/demo/Developer/Snowshift/.env.local", Added: true, Available: true},
				{Path: "/Users/demo/.npmrc", Tool: "npm", Available: true},
				{Path: "/opt/homebrew/etc/npmrc", Tool: "npm global", Available: true},
				{Path: "/Users/demo/.gitconfig", Tool: "Git", Available: true},
				{Path: "/Users/demo/.ssh/config", Tool: "SSH", Available: true},
				{Path: "/Users/demo/.zshrc", Tool: "Zsh", Available: true},
				{Path: "/Users/demo/.claude/CLAUDE.md", Tool: "Claude Code", Kind: "Instructions", Available: true},
				{Path: "/Users/demo/.codex/AGENTS.md", Tool: "Codex", Kind: "Instructions", Available: true},
				{Path: "/Users/demo/.agents/skills/code-review/SKILL.md", Tool: "Shared Skills", Kind: "Skill", Available: true},
			}
			for i, minutes := range []int{12, 5, 870, 1500, 30, 660, 84, 276, 3600} {
				items[i].SizeBytes = new(int64(150 + 173*i))
				items[i].ModifiedAt = new(now.Add(-time.Duration(minutes) * time.Minute).Unix())
			}
			return fileResult{items: items}
		}
		dir := transport.Home()
		if err := transport.ValidateHome(dir); err != nil {
			return fileResult{err: err}
		}
		items, err := project.DeveloperFiles(dir)
		return fileResult{items, err}
	}
}

func fileKey(f project.DeveloperFile, field string) string {
	switch field {
	case "folder":
		if f.Kind == "Skill" {
			return filepath.Dir(filepath.Dir(f.Path))
		}
		return filepath.Dir(f.Path)
	case "name":
		return f.Name()
	case "tool":
		if f.Kind == "Skill" && f.Tool != "Shared Skills" {
			return f.Tool + " · Skills"
		}
		if f.Added && f.Tool == "" {
			return "Added"
		}
		return f.Tool
	case "source":
		if f.Added {
			return "Added"
		}
		return "Detected"
	}
	return ""
}

func (f fileState) foldKey(id string) string { return fileGroups[f.group] + "\x00" + id }
func (f fileState) open(id string) bool      { return f.folds.open(f.foldKey(id)) }
func (f fileState) selected() fileRow {
	if f.index < len(f.rows) {
		return f.rows[f.index]
	}
	return fileRow{}
}
func (f *fileState) rebuild() {
	prior := f.selected()
	grouping, filter := fileGroups[f.group], fileFilters[f.filter]
	field := activeSort(fileSorts[:], f.order, grouping)
	q := strings.ToLower(strings.TrimSpace(f.search))
	rows := make([]fileRow, 0, len(f.items))
	for _, item := range f.items {
		switch filter {
		case "Pinned":
			if !item.Pinned {
				continue
			}
		case "Configs":
			if item.Kind != "" {
				continue
			}
		case "AI Tools":
			if item.Kind == "" {
				continue
			}
		case "Detected", "Added":
			if fileKey(item, "source") != filter {
				continue
			}
		}
		if q != "" && !strings.Contains(strings.ToLower(item.Path+" "+fileKey(item, "tool")+" "+item.Kind), q) {
			continue
		}
		rows = append(rows, fileRow{DeveloperFile: item, group: fileKey(item, grouping)})
	}
	f.count = len(rows)
	slices.SortFunc(rows, func(a, b fileRow) int {
		if order := comparePins(a.Pinned, b.Pinned); order != 0 {
			return order
		}
		if f.descending {
			a, b = b, a
		}
		if field == "modified" || field == "size" {
			left, right := a.ModifiedAt, b.ModifiedAt
			if field == "size" {
				left, right = a.SizeBytes, b.SizeBytes
			}
			if (left == nil) != (right == nil) {
				// The swap above must not bring unavailable values to the front.
				if (left == nil) == f.descending {
					return -1
				}
				return 1
			}
			if left != nil && *left != *right {
				return cmp.Compare(*left, *right)
			}
		} else if field != "name" {
			if order := compareNames(fileKey(a.DeveloperFile, field), fileKey(b.DeveloperFile, field)); order != 0 {
				return order
			}
		}
		return cmp.Or(compareNames(a.Name(), b.Name()), strings.Compare(a.Path, b.Path))
	})
	if grouping == "none" {
		f.rows = rows
	} else {
		groups := make(map[string][]fileRow)
		var ids []string
		for _, r := range rows {
			if len(groups[r.group]) == 0 {
				ids = append(ids, r.group)
			}
			groups[r.group] = append(groups[r.group], r)
		}
		// Only visible pins and the heading determine group order.
		slices.SortFunc(ids, func(a, b string) int {
			if order := comparePins(groups[a][0].Pinned, groups[b][0].Pinned); order != 0 {
				return order
			}
			if f.descending {
				a, b = b, a
			}
			return compareNames(a, b)
		})
		f.rows = make([]fileRow, 0, len(rows)+len(ids))
		for _, id := range ids {
			header := fileRow{group: id, count: len(groups[id])}
			header.Pinned = groups[id][0].Pinned
			f.rows = append(f.rows, header)
			if f.open(id) {
				f.rows = append(f.rows, groups[id]...)
			}
		}
	}
	f.index = min(f.index, max(0, len(f.rows)-1))
	for i, row := range f.rows {
		if row.header() && prior.Path != "" && fileKey(prior.DeveloperFile, grouping) == row.group {
			f.index = i
		}
		if prior.Path != "" && row.Path == prior.Path || row.header() && row.group == prior.group && prior.header() {
			f.index = i
			break
		}
	}
}

func (m *state) fileKey(key string) tea.Cmd {
	f := &m.files
	r := f.selected()
	switch key {
	case "q":
		return tea.Quit
	case "esc":
		if f.query == "" && f.filter == 0 {
			return m.openTab(portsTab)
		}
		f.query, f.search, f.filter = "", "", 0
	case "up", "k", "down", "j":
		if n := len(f.rows); n > 0 {
			delta := 1
			if key == "up" || key == "k" {
				delta = -1
			}
			f.index = (f.index + delta + n) % n
		}
		return nil
	case "r":
		return m.readFiles()
	case "s":
		f.order = nextSort(fileSorts[:], f.order, fileGroups[f.group])
	case "S":
		f.descending = !f.descending
	case "F":
		f.filter = (f.filter + 1) % len(fileFilters)
	case "g":
		f.group = (f.group + 1) % len(fileGroups)
	case "enter", "left", "right", "f", "y":
		if r.header() && (key == "enter" || key == "right") || key == "left" && r.group != "" {
			f.folds.set(f.foldKey(r.group), key != "left" && (key == "right" || !f.open(r.group)))
		} else if r.Path != "" && (key == "enter" || key == "f" || key == "y") {
			if m.sim != nil {
				m.feedback("Demo · file actions disabled")
				return nil
			}
			if key == "enter" && m.readOnly {
				m.feedback("Read only · editing disabled")
				return nil
			}
			if key != "y" && !r.Available {
				m.feedback("File unavailable · r refreshes")
				return nil
			}
			return fileAction(m.ctx, r.Path, key)
		} else {
			return nil
		}
	default:
		return nil
	}
	f.rebuild()
	if key == "F" && f.filter != 0 {
		m.revealMatches()
	}
	return nil
}

func fileAction(ctx context.Context, path, key string) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
		defer cancel()
		if key == "y" {
			cmd := exec.CommandContext(ctx, "/usr/bin/pbcopy")
			cmd.Stdin = strings.NewReader(path)
			if cmd.Run() != nil {
				return actionResult("Could not copy path")
			}
			return actionResult("Copied path")
		}
		info, err := os.Stat(path)
		if !filepath.IsAbs(path) || err != nil || !info.Mode().IsRegular() {
			return actionResult("File unavailable · r refreshes")
		}
		// -t explicitly selects the text editor, even for a shell script.
		flag := "-t"
		if key == "f" {
			flag = "-R"
		}
		if exec.CommandContext(ctx, "/usr/bin/open", flag, path).Run() != nil {
			return actionResult("Could not open file")
		}
		return actionResult("Opened file")
	}
}

func (m *state) fileLines() []string {
	f, w := &m.files, m.w
	order := activeSort(fileSorts[:], f.order, fileGroups[f.group]) + sortArrow(f.descending)
	status := ""
	if f.busy {
		status = "Checking…"
	}
	base := fmt.Sprintf("Files · %s %d", filterLabel(fileFilters[f.filter]), f.count)
	lines := []string{m.viewTop(base, fileGroups[f.group], f.search, order, status)}
	name := min(28, (w-6)/3)
	modified, size := 0, 0
	if w >= 80 {
		size = 10
	}
	if w >= 72 {
		modified = 11
		name = min(28, (w-6-modified-size)/3)
	}
	detail := "TOOL"
	if fileFilters[f.filter] == "AI Tools" && fileGroups[f.group] == "tool" {
		detail = "TYPE"
	}
	lines = append(lines, m.box(m.c("  "+pad("FILE", name)+pad(detail, 16)+pad("SIZE", size)+pad("MODIFIED", modified)+"PATH", dim), w))
	n := max(1, m.h-9)
	start := min(max(0, f.index-n/2), max(0, len(f.rows)-n))
	for i := start; i < min(start+n, len(f.rows)); i++ {
		r := f.rows[i]
		mark, back := "  ", bg
		if i == f.index {
			mark, back = "› ", sel
		}
		if r.header() {
			arrow := groupPrefix(f.open(r.group), r.Pinned)
			count := fmt.Sprintf(" %d file", r.count)
			if r.count != 1 {
				count += "s"
			}
			lines = append(lines, m.box(m.paint.style(mark+arrow+pad(model.Clean(r.group), w-6-width(arrow+count))+count, cyan, back, true), w))
			continue
		}
		source, col := r.Tool, dim
		if source == "" {
			source = "Added"
		}
		if detail == "TYPE" {
			source = r.Kind
			col = purple
		}
		if r.Added {
			col = mint
		}
		if !r.Available {
			source, col = "Unavailable", gold
		}
		filename := r.Name()
		if r.Pinned {
			filename = "★ " + filename
		}
		cell := m.paint.style(mark, cyan, back, true) + m.paint.style(pad(model.Clean(filename), name-1)+" ", fg, back, i == f.index)
		age := ""
		if modified > 0 && r.ModifiedAt != nil {
			age = project.Age(*r.ModifiedAt, m.now)
		}
		cell += m.paint.style(pad(source, 16), col, back, false)
		amount := ""
		if size > 0 && r.SizeBytes != nil {
			amount = project.FormatSize(*r.SizeBytes)
		}
		cell += m.paint.style(pad(amount, size)+pad(age, modified)+pad(model.Clean(r.Path), w-name-22-modified-size), dim, back, false)
		lines = append(lines, m.box(cell, w))
	}
	if len(f.rows) == 0 {
		text := "No files · lightkeeper files add PATH"
		if f.search != "" || f.filter != 0 {
			text = "No matching files · Esc clears filters"
		}
		if f.search == "" && fileFilters[f.filter] == "AI Tools" {
			text = "No AI files · lightkeeper files templates"
		}
		if f.busy {
			text = "Checking files…"
		}
		lines = append(lines, m.box(m.c(text, dim), w))
	}
	lines = append(lines, m.bottom(w))
	selected := f.selected()
	info := selected.Path
	if selected.SizeBytes != nil && size == 0 {
		info = project.FormatSize(*selected.SizeBytes) + " · " + info
	}
	if selected.ModifiedAt != nil {
		stamp := "Modified " + time.Unix(*selected.ModifiedAt, 0).In(m.now.Location()).Format("2006-01-02 15:04")
		if width(info+stamp)+4 <= w {
			info += " · " + stamp
		} else if modified == 0 {
			info = project.Age(*selected.ModifiedAt, m.now) + " · " + info
		}
	}
	actions := " ↑↓ move  Enter edit  f Finder  y copy path"
	if m.readOnly {
		actions = " ↑↓ move  f Finder  y copy path"
	}
	if m.sim != nil {
		actions = " ↑↓ move  Demo · file actions disabled"
	}
	if !selected.Available && selected.Path != "" && m.sim == nil {
		actions = " Unavailable · y copy path"
	}
	if selected.Path == "" {
		actions = " r refresh   lightkeeper files add PATH"
	}
	if selected.header() {
		info = selected.group
		actions = " ↑↓ move  Enter fold  ← collapse  → expand"
	}
	lines = append(lines, m.c(" "+model.Clean(info), fg))
	note := " / find  F filter  s sort  S reverse  g group"
	if f.err != "" {
		note = " " + f.err
	} else if m.notice != "" && m.now.Before(m.until) {
		note = " " + m.notice
	} else if progress := m.stopProgress(); progress != "" {
		note = " " + progress
	}
	return m.listFooter(lines, note, actions, " r refresh  Tab ports  ? help  q quit")
}

package tui

import (
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"

	"lightkeeper/internal/model"
)

type dashboardTab int

const (
	portsTab dashboardTab = iota
	projectsTab
	filesTab
	tabCount
)

func (m *state) openTab(tab dashboardTab) tea.Cmd {
	m.clear()
	m.tab = tab
	if m.work.inspection != nil {
		m.work.inspection.open = false
	}
	switch tab {
	case projectsTab:
		return m.readWorkspace()
	case filesTab:
		return m.readFiles()
	case portsTab:
		return m.loadPortPins(nil, false)
	}
	return nil
}

// Keep badges ahead of search text. On small screens, shorten the group
// label and give it priority over the sort field, but keep status warnings.
func (m *state) viewTop(title, group, query, order, status string) string {
	right := order
	if status != "" {
		right = status
	}
	if group != "" && group != "none" {
		room := m.w - width(title) - 8 // borders and padding around both labels
		badge := " [by " + group + "]"
		if width(badge+right) > room {
			badge = " [" + group + "]"
		}
		if width(badge+right) > room && status == "" {
			right = ""
		}
		if width(badge+right) <= room {
			title += badge
		}
	}
	if query != "" {
		title += " / " + query
	}
	return m.top(title, right, m.w)
}

func filterLabel(filter string) string {
	if filter == "All" {
		return filter
	}
	return "[" + filter + "]"
}

// Files and Projects sort within each group. Activity already separates
// running projects from idle ones, so the running-first sort adds nothing.
func redundantSort(field, group string) bool {
	return field == group || field == runningFirst && group == "activity"
}

// Fall back without overwriting the preferred field when grouping changes.
func activeSort(fields []string, preferred int, group string) string {
	if redundantSort(fields[preferred], group) {
		return "name"
	}
	return fields[preferred]
}

func nextSort(fields []string, preferred int, group string) int {
	current := activeSort(fields, preferred, group)
	next := (slices.Index(fields, current) + 1) % len(fields)
	if redundantSort(fields[next], group) {
		next = (next + 1) % len(fields)
	}
	return next
}

func sortArrow(descending bool) string {
	if descending {
		return "↓"
	}
	return "↑"
}

// Each tab owns individual overrides. G applies to every group, even before
// its tab has loaded. An ungrouped view never consults the disclosure state.
type groupState struct {
	collapsed bool
	overrides map[string]bool
}

func (g groupState) open(id string) bool {
	if value, ok := g.overrides[id]; ok {
		return value
	}
	return !g.collapsed
}
func (g *groupState) set(id string, open bool) {
	if g.overrides == nil {
		g.overrides = make(map[string]bool)
	}
	g.overrides[id] = open
}

func (m *state) toggleAllGroups() {
	anyOpen, found := false, false
	check := func(open bool) { found = true; anyOpen = anyOpen || open }
	switch m.tab {
	case projectsTab:
		for _, row := range m.work.rows {
			if row.header() {
				check(m.work.view.open(row.group))
			}
		}
	case filesTab:
		for _, row := range m.files.rows {
			if row.header() {
				check(m.files.open(row.group))
			}
		}
	default:
		for _, row := range m.rows {
			if row.Group != nil {
				check(m.folds.open(row.key()))
			}
		}
	}
	if !found {
		m.feedback("No groups in this view · g to group")
		return
	}
	m.folds = groupState{collapsed: anyOpen}
	m.work.view.folds = m.folds
	m.files.folds = m.folds
	m.filter()
	m.work.replace(m.work.items)
	m.files.rebuild()
}

// Search, help and navigation are intercepted only when no port action
// or Git detail is open. Search text cannot be interpreted as a shortcut.
func (m *state) navigate(key, text string) (tea.Cmd, bool) {
	if m.mode == "find" {
		switch key {
		case "esc":
			m.clear()
			m.updateResults()
			if m.tab == portsTab {
				m.selectRow(m.prior)
			}
		case "enter":
			value := strings.TrimSpace(m.input)
			switch m.tab {
			case projectsTab:
				m.work.query = value
			case filesTab:
				m.files.query = value
			default:
				m.query = value
			}
			m.clear()
			m.updateResults()
		case "backspace", "ctrl+h":
			if r := []rune(m.input); len(r) > 0 {
				m.input = string(r[:len(r)-1])
			}
		default:
			if len(m.input)+len(text) <= 80 {
				m.input += model.Clean(text)
			}
		}
		if m.mode == "find" {
			m.updateResults()
			if m.input != "" {
				m.revealMatches()
			}
		}
		return nil, true
	}
	if m.mode == "help" {
		if key == "q" {
			return tea.Quit, true
		}
		m.clear()
		return nil, true
	}
	if m.mode != "" && m.mode != "detail" {
		return nil, false
	}
	if key == "tab" || key == "shift+tab" {
		delta := dashboardTab(1)
		if key == "shift+tab" {
			delta = tabCount - 1
		}
		return m.openTab((m.tab + delta) % tabCount), true
	}
	if m.tab == projectsTab && m.work.inspection != nil && m.work.inspection.open {
		return nil, false
	}
	switch key {
	case "?":
		m.mode = "help"
	case "/":
		m.mode = "find"
		switch m.tab {
		case projectsTab:
			m.input = m.work.query
		case filesTab:
			m.input = m.files.query
		default:
			m.input = m.query
			m.prior = m.sel().key()
		}
	case "P":
		return m.togglePin(), true
	case "G":
		m.clear()
		m.toggleAllGroups()
	default:
		return nil, false
	}
	return nil, true
}

func (m *state) updateResults() {
	switch m.tab {
	case projectsTab:
		w := &m.work
		w.view.query = w.query
		if m.mode == "find" {
			w.view.query = m.input
		}
		w.replace(w.items)
	case filesTab:
		m.files.search = m.files.query
		if m.mode == "find" {
			m.files.search = m.input
		}
		m.files.rebuild()
	default:
		m.filter()
	}
}

// Filter changes reveal only matching groups. A refresh must preserve
// a later manual collapse. Rebuild only if a heading actually opened.
func (m *state) revealMatches() {
	changed := false
	reveal := func(g *groupState, key string) {
		if !g.open(key) {
			g.set(key, true)
			changed = true
		}
	}
	switch m.tab {
	case projectsTab:
		w := &m.work
		for _, r := range w.rows {
			if r.header() {
				reveal(&w.view.folds, w.view.foldKey(r.group))
			}
		}
	case filesTab:
		for _, r := range m.files.rows {
			if r.header() {
				reveal(&m.files.folds, m.files.foldKey(r.group))
			}
		}
	default:
		if !m.grouped {
			return
		}
		for _, r := range m.rows {
			if r.Group != nil {
				reveal(&m.folds, r.key())
			}
		}
	}
	if changed {
		m.updateResults()
	}
}

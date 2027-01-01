package tui

import (
	"time"

	tea "charm.land/bubbletea/v2"

	"lightkeeper/internal/model"
)

func (m *state) toggleMode() tea.Cmd {
	if m.sim != nil {
		m.feedback("Demo only · start without --demo for real listeners")
		return nil
	}
	if m.busy {
		m.feedback("Waiting for the current change to finish")
		return nil
	}
	if m.enablingLive || m.writable() {
		m.readOnly, m.enablingLive = true, false
		m.feedback("Read only · existing schedules stay active")
		return nil
	}
	// Never enable actions from a cached snapshot. If a scan is already
	// running, its result will complete the request.
	m.readOnly, m.enablingLive = true, true
	return m.scan()
}

func (m *state) submit() tea.Cmd {
	if !m.writable() {
		m.clear()
		return nil
	}
	r := m.draft
	label := map[string]string{"lease": "Lease set", "at": "Curfew set", "release": "No limit · still running"}[r.Op]
	m.clear()
	if m.sim != nil {
		if e := m.sim.Apply(r); e != nil {
			label = e.Message
		}
		m.accept(m.sim.S, "DEMO")
		m.feedback(label)
		return nil
	}
	if r.Op == "stop" {
		m.sendingStop = r.Target
	}
	write := m.write
	m.busy = true
	return func() tea.Msg {
		if e := write(r); e != nil {
			return done{e.Message}
		}
		return done{label}
	}
}

func (m *state) preview() (string, bool) {
	if m.mode == "lease" {
		sec := model.Duration(m.input)
		if sec == 0 {
			return "30m · 45m · 1h · 2h", false
		}
		return model.When(m.now, m.now.Add(time.Duration(sec)*time.Second)), true
	}
	if m.draft.Deadline != nil {
		return model.When(m.now, *m.draft.Deadline), m.draft.Deadline.After(m.now)
	}
	d, e := model.Curfew(m.now, m.input)
	if e != nil {
		return e.Error(), false
	}
	return model.When(m.now, d), true
}

func (m *state) key(k tea.KeyPressMsg) tea.Cmd {
	key := k.String()
	if k.Text != "" {
		key = k.Text
	}
	if key == "ctrl+c" || key == "ctrl+d" || key == "q" && (m.w < 46 || m.h < 10) {
		return tea.Quit
	}
	m.notice = ""
	if cmd, handled := m.navigate(key, k.Text); handled {
		return cmd
	}
	switch m.tab {
	case projectsTab:
		return m.workspaceKey(key)
	case filesTab:
		return m.fileKey(key)
	}
	if key == "esc" {
		if m.mode == "" {
			m.query = ""
			m.filterIndex = 0
			m.filter()
		} else {
			m.clear()
		}
		return nil
	}
	if m.mode == "stop" {
		if key == "y" && m.scopeFits() {
			return m.submit()
		}
		m.clear()
		return nil
	}
	if m.mode == "lease" || m.mode == "at" {
		switch key {
		case "enter":
			if m.draft.Deadline != nil && !m.draft.Deadline.After(m.now) {
				d, err := model.Curfew(m.now, m.input)
				if err == nil {
					m.draft.Deadline = model.Ptr(d.UTC())
				}
				m.feedback("Preview passed · review again")
				return nil
			}
			if _, ok := m.preview(); !ok || !m.scopeFits() {
				return nil
			}
			m.draft.Seconds = model.Duration(m.input)
			if m.mode == "at" && m.draft.Deadline == nil {
				d, _ := model.Curfew(m.now, m.input)
				m.draft.Deadline = model.Ptr(d.UTC())
			}
			return m.submit()
		case "backspace", "ctrl+h":
			if r := []rune(m.input); len(r) > 0 {
				m.input = string(r[:len(r)-1])
			}
		default:
			if len(m.input)+len(k.Text) <= 80 {
				m.input += model.Clean(k.Text)
			}
		}
		if m.mode == "at" {
			m.draft.Deadline = nil
			if d, e := model.Curfew(m.now, m.input); e == nil {
				m.draft.Deadline = model.Ptr(d.UTC())
				m.draft.Zone = m.s.Zone
			}
		}
		return nil
	}
	if key == "q" {
		return tea.Quit
	}
	cur := m.sel()
	switch key {
	case " ":
		m.frozen = !m.frozen
	case "m":
		return m.toggleMode()
	case "p":
		m.fullProcess = !m.fullProcess
	case "h":
		m.clear()
		m.hideProtected = !m.hideProtected
		if (!m.hideProtected && portFilters[m.filterIndex] != "Pinned") || portFilters[m.filterIndex] == "Protected" {
			m.filterIndex = 0
		}
		m.filter()
	case "g":
		m.clear()
		m.grouped = !m.grouped
		m.filter()
	case "left":
		if m.grouped {
			m.fold(false)
		}
	case "right":
		if cur.Group != nil {
			m.fold(true)
		}
	case "s", "S", "F":
		m.clear()
		switch key {
		case "s":
			m.order = (m.order + 1) % len(portSorts)
		case "S":
			m.descending = !m.descending
		case "F":
			m.filterIndex = (m.filterIndex + 1) % len(portFilters)
			if m.hideProtected && portFilters[m.filterIndex] == "Protected" {
				m.filterIndex = (m.filterIndex + 1) % len(portFilters)
			}
		}
		m.filter()
		if key == "F" && m.filterIndex != 0 {
			m.revealMatches()
		}
	case "up", "k", "down", "j":
		if len(m.rows) > 0 {
			delta := 1
			if key == "up" || key == "k" {
				delta = -1
			}
			m.idx = (m.idx + delta + len(m.rows)) % len(m.rows)
		}
	case "enter":
		if cur.Group != nil {
			m.fold(!m.folds.open(cur.key()))
		} else if m.mode == "detail" {
			m.clear()
		} else if cur.ID != "" {
			m.mode = "detail"
		}
	case "o", "y", "f":
		return m.quickAction(key, cur)
	case "l", "c", "r", "x":
		if cur.Group != nil {
			m.feedback("Select a port inside the group first")
			return nil
		}
		if cur.ID == "" {
			return nil
		}
		if m.stopping(cur.ID) {
			return nil
		}
		if cur.Protected != nil {
			m.feedback("Protected · " + *cur.Protected)
			return nil
		}
		if !m.writable() {
			if !m.s.Partial && !m.busy && !m.enablingLive {
				m.feedback("Read only · press m for live mode")
			}
			return nil
		}
		m.mode = map[string]string{"l": "lease", "c": "at", "r": "release", "x": "stop"}[key]
		m.draft = model.Request{V: 1, ID: "terminal", Target: cur.ID, Revision: cur.Revision, Op: m.mode}
		if key == "r" {
			return m.submit()
		}
	}
	return nil
}

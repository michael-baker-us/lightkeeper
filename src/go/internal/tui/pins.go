package tui

import (
	tea "charm.land/bubbletea/v2"

	"lightkeeper/internal/project"
	"lightkeeper/internal/transport"
)

// Compare pins before sort direction and missing values on every tab.
func comparePins(a, b bool) int {
	if a == b {
		return 0
	}
	if a {
		return -1
	}
	return 1
}

func groupPrefix(open, hasPins bool) string {
	if open {
		return "▾ "
	}
	if hasPins {
		return "▸ ★ "
	}
	return "▸ "
}

type portPinsResult struct {
	pins []project.PortPin
	err  error
}

// Read on entry and after edits, never during listener scans.
func (m *state) loadPortPins(change *project.PortPin, add bool) tea.Cmd {
	if m.sim != nil || m.loadingPins {
		return nil
	}
	m.loadingPins = true
	return func() tea.Msg {
		dir := transport.Home()
		if err := transport.ValidateHome(dir); err != nil {
			return portPinsResult{err: err}
		}
		if change != nil {
			if err := project.PinPort(dir, *change, add); err != nil {
				return portPinsResult{err: err}
			}
		}
		pins, err := project.PortPins(dir)
		return portPinsResult{pins, err}
	}
}

func (m *state) togglePin() tea.Cmd {
	if !m.writable() {
		m.feedback("Read only · pinning disabled")
		return nil
	}
	switch m.tab {
	case projectsTab:
		w := &m.work
		if w.busy {
			return nil
		}
		if w.index >= len(w.rows) || w.rows[w.index].header() {
			m.feedback("Select a project to pin")
			return nil
		}
		p := w.rows[w.index]
		if !p.Pinned && p.Git == nil && p.Branch == "" {
			m.feedback("Select a Git worktree to pin")
			return nil
		}
		if m.sim != nil {
			if w.demoPins == nil {
				w.demoPins = make(map[string]bool)
			}
			w.demoPins[p.Path] = !p.Pinned
			w.applyDemoPreferences(w.items)
			w.replace(w.items)
			return nil
		}
		w.busy = true
		return func() tea.Msg {
			_, err := project.Pin(transport.Home(), p.Path, !p.Pinned)
			return projectChangeResult{err}
		}
	case filesTab:
		f := &m.files
		r := f.selected()
		if f.busy {
			return nil
		}
		if r.Path == "" {
			m.feedback("Select a file to pin")
			return nil
		}
		if m.sim != nil {
			for i := range f.items {
				if f.items[i].Path == r.Path {
					f.items[i].Pinned = !r.Pinned
				}
			}
			f.rebuild()
			return nil
		}
		f.busy = true
		return func() tea.Msg {
			dir := transport.Home()
			if err := project.PinFile(dir, r.Path, !r.Pinned); err != nil {
				return fileResult{err: err}
			}
			items, err := project.DeveloperFiles(dir)
			return fileResult{items, err}
		}
	default:
		r := m.sel()
		if r.ID == "" || r.Group != nil {
			m.feedback("Select a port to pin")
			return nil
		}
		pin := project.ListenerPin(r.Target, r.Port)
		if m.sim != nil {
			if m.pins == nil {
				m.pins = make(map[project.PortPin]bool)
			}
			m.pins[pin] = !r.pinned
			m.filter()
			return nil
		}
		return m.loadPortPins(&pin, !r.pinned)
	}
}

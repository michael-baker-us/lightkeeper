package tui

import (
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
)

func (m *state) View() tea.View {
	view := tea.NewView(m.render())
	view.AltScreen = true
	return view
}

func (m *state) scope() string {
	t := m.sel()
	return fmt.Sprintf("%s · PID %d · %s", t.Owner, t.PID, t.Scope())
}

func (m *state) scopeFits() bool {
	return width(m.scope())+2 <= m.w && width(m.input)+37 <= m.w && m.h >= 10 && m.w >= 46
}

func (m *state) footer() []string {
	if m.mode == "help" {
		return []string{m.c(" j/k ↑↓ select   / search   s sort   Enter details", cyan), m.c(" l lease   c curfew   r release   x stop", cyan), m.c(" Space freeze RSS   Esc back   q quit", dim)}
	}
	if m.mode == "find" {
		return []string{m.badge("Find", purple) + " " + m.input + "▏", m.c(" Enter keep   Esc restore", dim)}
	}
	if m.draft.Target != "" {
		if !m.scopeFits() {
			return []string{m.c(" Widen to review all ports · Esc cancel", gold)}
		}
		scope := m.c(" "+m.scope(), mint)
		if m.mode == "stop" {
			return []string{scope, m.c(" Stop now?   y confirm   Enter / Esc cancel", red)}
		}
		preview, ok := m.preview()
		col := dim
		if ok {
			col = mint
		}
		name := "Lease"
		if m.mode == "at" {
			name = "Curfew"
		}
		hint := " Enter apply   Esc cancel"
		if m.notice != "" {
			hint = " " + m.notice
		}
		return []string{scope, m.badge(name, purple) + " " + m.input + "▏  " + m.c(preview, col), m.c(hint, dim)}
	}
	note := "No scheduled stops"
	var end *time.Time
	for _, t := range m.s.Targets {
		d := t.Schedule.Deadline
		if d != nil && (end == nil || d.Before(*end)) {
			end = d
			note = "Next stop  " + t.Owner + " " + t.Scope() + "  ·  " + d.In(m.now.Location()).Format("15:04:05")
		}
	}
	col := mint
	if m.s.Partial {
		note = "Some processes are hidden · scan incomplete"
		col = gold
	}
	if m.status == "STALE" {
		note = "Stale · reconnecting"
		col = gold
	}
	if m.busy {
		note = "Waiting for service…"
	}
	if m.notice != "" && m.now.Before(m.until) {
		note = m.notice
		col = gold
	}
	out := []string{m.c(" "+note, col)}
	keys := ""
	for _, pair := range [][2]string{{"↑↓", "move"}, {"/", "find"}, {"s", "sort"}, {"l", "lease"}, {"c", "curfew"}, {"r", "release"}, {"x", "stop"}, {"?", "help"}, {"q", "quit"}} {
		color := "#ADC1E2"
		if pair[0] == "x" {
			color = red
		}
		part := m.badge(pair[0], color) + " " + pair[1] + "  "
		if width(keys+part) > m.w {
			out = append(out, keys)
			keys = ""
		}
		keys += part
	}
	return append(out, keys)
}

func (m *state) render() string {
	w, h := m.w, m.h
	if w < 46 || h < 10 {
		return strings.TrimSpace(pad("q quits · Resize to 60×20", max(0, w)))
	}
	count, timed, rss := m.s.Stats()
	head := m.badge("◐ PORTSIDE", purple) + fmt.Sprintf("  %d ports", count)
	if w >= 66 {
		head += m.c("  /  ", line) + m.c(fmt.Sprintf("%.2f GiB", float64(rss)/(1<<30)), mint) + m.c("  /  ", line) + m.c(fmt.Sprintf("%d timed", timed), cyan)
	} else if w >= 55 {
		head += fmt.Sprintf(" · %d timed", timed)
	}
	status := m.status
	col := purple
	if status == "LIVE" {
		col = mint
	} else if status != "DEMO" {
		col = gold
	}
	if m.s.Partial {
		status = "PARTIAL"
		col = gold
	}
	lines := []string{m.span(head, m.paint.style(" "+status+" ", col, sel, true)+m.c(m.now.Format(" 15:04:05 "), dim), w)}
	footer := m.footer()
	if h >= 23 {
		lines = append(lines, "")
	}
	spare := h - len(lines) - len(footer) - 4
	panels := m.panels(spare - 1)
	if len(panels) >= spare {
		panels = nil
	}
	n := max(1, spare-len(panels))
	lines = append(lines, m.table(n)...)
	lines = append(lines, panels...)
	if len(lines)+len(footer) < h && h >= 23 {
		lines = append(lines, "")
	}
	lines = append(lines, footer...)
	for len(lines) < h {
		lines = append(lines, "")
	}
	for i, s := range lines {
		if m.paint.ascii {
			s = ascii.Replace(s)
		}
		s = pad(s, w)
		if !m.paint.plain && m.paint.profile != 0 && !m.paint.low {
			base := "\x1b[48;2;16;19;30m"
			if m.paint.profile == colorprofile.ANSI256 {
				base = "\x1b[48;5;233m"
			}
			if m.paint.profile == colorprofile.ANSI256 {
				base += "\x1b[38;5;255m"
			} else {
				base += "\x1b[38;2;226;231;245m"
			}
			s = strings.ReplaceAll(s, "\x1b[m", "\x1b[0m")
			s = base + strings.ReplaceAll(s, "\x1b[0m", "\x1b[0m"+base) + "\x1b[0m"
		}
		lines[i] = s
	}
	return strings.Join(lines[:min(h, len(lines))], "\n")
}

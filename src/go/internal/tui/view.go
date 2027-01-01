package tui

import (
	"fmt"
	"math"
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

func (m *state) stopping(id string) bool {
	if id == "" || m.status == "STALE" {
		return false
	}
	if id == m.sendingStop {
		return true
	}
	for _, stop := range m.s.Stopping {
		if stop.Target == id {
			return true
		}
	}
	return false
}

// A growing and shrinking segment indicates activity, not a completion estimate.
func stopSweep(width, frame int) string {
	width = max(1, width)
	phase := (float64(frame%sweepFrames) + 0.5) / sweepFrames
	edge := func(start float64) int {
		t := min(1, max(0, (phase-start)/0.66))
		return int(math.Round(float64(width) * t * t * (3 - 2*t)))
	}
	left := min(width-1, edge(0.34))
	right := max(left+1, edge(0))
	return strings.Repeat("┄", left) + strings.Repeat("━", right-left) + strings.Repeat("┄", width-right)
}

func (m *state) hasStopActivity() bool {
	return m.status != "STALE" && !m.s.Partial && (len(m.s.Stopping) > 0 || m.sendingStop != "")
}

func (m *state) stopProgress() string {
	if !m.hasStopActivity() {
		return ""
	}
	suffix := "  " + stopSweep(min(18, m.w/4), m.sweepFrame)
	var owner, scope string
	switch len(m.s.Stopping) {
	case 0:
		target, ok := m.s.Find(m.sendingStop)
		if !ok {
			return ""
		}
		owner, scope = target.Owner, target.Scope()
	case 1:
		owner, scope = m.s.Stopping[0].Owner, m.s.Stopping[0].Scope
	default:
		return fmt.Sprintf("Stopping %d processes", len(m.s.Stopping)) + suffix
	}
	room := m.w - width(suffix) - 2
	if ports := strings.Fields(scope); len(ports) > 1 && width(owner+scope)+10 > room {
		scope = fmt.Sprintf("%s +%d", ports[0], len(ports)-1)
	}
	owner = strings.TrimSpace(pad(owner, room-width(scope)-10))
	return "Stopping " + owner + " " + scope + suffix
}

func (m *state) footer() []string {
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
		if m.notice != "" && m.now.Before(m.until) {
			hint = " " + m.notice
		}
		return []string{scope, m.badge(name, purple) + " " + m.input + "▏  " + m.c(preview, col), m.c(hint, dim)}
	}
	note := "No scheduled stops"
	var end *time.Time
	for _, t := range m.list.Targets {
		d := t.Schedule.Deadline
		if d != nil && (end == nil || d.Before(*end)) {
			end = d
			note = "Next stop  " + t.Owner + " " + t.Scope() + "  ·  " + d.In(m.now.Location()).Format("15:04:05")
		}
	}
	col := mint
	if t := m.sel(); t.Group != nil {
		note = "Enter expand · select a port for details"
		if m.folds.open(t.key()) {
			note = "Enter collapse · ↓ select a port"
		}
	} else if t.child {
		note = "← collapse · Enter details   ·   " + note
	}
	if m.status == "READ ONLY" {
		note = "Direct scan · press m to start live mode"
		col = gold
	}
	if m.s.Partial {
		note = "Some processes are hidden · scan incomplete"
		col = gold
	}
	if m.status == "STALE" {
		note = "Stale · reconnecting"
		col = gold
	}
	if m.enablingLive || m.starting {
		note = "Connecting to service…"
	}
	if m.busy {
		note = "Waiting for service…"
	}
	if m.notice != "" && m.now.Before(m.until) {
		note = m.notice
		col = gold
	} else if progress := m.stopProgress(); progress != "" {
		note, col = progress, purple
	}
	out := []string{m.c(" "+note, col)}
	keys := ""
	groupLabel := "group"
	if m.grouped {
		groupLabel = "flat"
	}
	processLabel := "names"
	if m.fullProcess {
		processLabel = "compact"
	}
	move := "move"
	if m.w < 64 {
		move = ""
	}
	protectionLabel := "hide protected"
	if m.hideProtected {
		protectionLabel = "show protected"
	}
	actions := [][2]string{{"↑↓", move}, {"Tab", "projects"}, {"/", "find"}, {"F", "filter"}, {"s", "sort"}, {"S", "reverse"}, {"g", groupLabel}, {"p", processLabel}, {"h", protectionLabel}}
	if m.sim == nil && !m.busy {
		mode := "live"
		if m.writable() {
			mode = "read only"
		} else if m.enablingLive {
			mode = "cancel"
		}
		actions = append(actions, [2]string{"m", mode})
	}
	if m.sel().ID != "" && m.sel().Protected == nil && !m.stopping(m.sel().ID) && m.writable() {
		actions = append(actions, [2]string{"l", "lease"}, [2]string{"c", "curfew"}, [2]string{"r", "release"}, [2]string{"x", "stop"})
	}
	actions = append(actions, [2]string{"?", "help"}, [2]string{"q", "quit"})
	for _, pair := range actions {
		color := "#ADC1E2"
		if pair[0] == "x" {
			color = red
		}
		part := m.badge(pair[0], color) + pair[1] + " "
		if width(keys+part) > m.w {
			out = append(out, keys)
			keys = ""
		}
		keys += part
	}
	return append(out, keys)
}

func (m *state) listFooter(lines []string, note, commands, back string) []string {
	lines = lines[:min(len(lines), m.h-4)]
	for len(lines) < m.h-4 {
		lines = append(lines, "")
	}
	if m.mode == "find" {
		return append(append(lines, ""), m.footer()...)
	}
	return append(lines, m.c(note, dim), m.c(commands, cyan), m.c(back, cyan))
}

func (m *state) helpLines() []string {
	keys := []string{
		" Tab / Shift+Tab   next / previous view",
		" ↑↓ j/k move   / find   F filter   P pin ★",
		" s sort   S direction   g group   G fold all",
		" ← collapse   → expand   Enter open",
	}
	title := "Ports"
	switch m.tab {
	case projectsTab:
		title = "Projects"
		keys = append(keys, " d Git details   h hidden   H hide/unhide", " r refresh   R rescan   Enter show ports", " f Finder  t Terminal  v VS Code  z size")
	case filesTab:
		title = "Files"
		keys = append(keys, " r refresh   f Finder   y copy path", " lightkeeper files add|remove PATH", " lightkeeper files templates · create ID")
	default:
		keys = append(keys, " h protected   p full names   * network", " o browser   y copy URL/address   f Finder")
		if m.sim != nil {
			keys[0] = " Tab / Shift+Tab views   Space freeze RSS"
		}
		actions := " l lease   c curfew   r release   x stop"
		if !m.writable() {
			actions = " Read only · m to enable live controls"
		}
		keys = append(keys, actions)
		if m.sim == nil {
			keys[0] = " Tab views   m live/read only   Space freeze"
		}
	}
	keys = append(keys, " Esc back   q quit")
	lines := []string{m.c(" "+title+" · Shortcuts", purple)}
	for _, line := range keys {
		lines = append(lines, m.c(line, cyan))
	}
	return lines
}

func countLabel(n int, noun string) string {
	if n != 1 {
		noun += "s"
	}
	return fmt.Sprintf("  %d %s", n, noun)
}

func (m *state) render() string {
	w, h := m.w, m.h
	if w < 46 || h < 10 {
		return strings.TrimSpace(pad("q quits · Resize to 60×20", max(0, w)))
	}
	head := m.badge("◐ LIGHTKEEPER", purple)
	switch m.tab {
	case filesTab:
		head += countLabel(m.files.count, "file")
	case projectsTab:
		head += countLabel(m.work.count, "project")
	case portsTab:
		count, timed, rss := m.list.Stats()
		head += countLabel(count, "port")
		if w >= 70 {
			head += m.c("  /  ", line) + m.c(fmt.Sprintf("%.2f GiB", float64(rss)/(1<<30)), mint) + m.c("  /  ", line) + m.c(fmt.Sprintf("%d scheduled", timed), cyan)
		} else if w >= 59 {
			head += fmt.Sprintf(" · %d scheduled", timed)
		}
	}
	status := m.status
	if status == "LIVE" && m.readOnly {
		status = "READ ONLY"
	}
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
	if m.mode == "help" {
		lines = append(lines, m.helpLines()...)
	} else if m.tab == filesTab {
		lines = append(lines, m.fileLines()...)
	} else if m.tab == projectsTab {
		lines = append(lines, m.workspaceLines()...)
	} else {
		footer := m.footer()
		if h >= 23 {
			lines = append(lines, "")
		}
		spare := h - len(lines) - len(footer) - 4
		cols := m.columns()
		available := spare - m.processHeight(m.sel(), cols.process)
		if available < 0 && m.mode == "" {
			// Keep the full name visible in short windows before dropping any
			// controls needed to review or confirm an action.
			spare += len(footer) - 1
			if m.stopProgress() != "" || m.notice != "" && m.now.Before(m.until) {
				footer = footer[:1]
			} else if m.processHeight(m.sel(), cols.process) > spare {
				footer = []string{m.c(" Enlarge to see full name · p compact · q quit", gold)}
			} else {
				footer = []string{m.c(" p compact   ? help   q quit", dim)}
			}
		}
		panels := m.panels(available)
		if len(panels) > available {
			panels = nil
		}
		n := max(1, spare-len(panels))
		if spare > 0 {
			lines = append(lines, m.table(n, cols)...)
			lines = append(lines, panels...)
		}
		if len(lines)+len(footer) < h && h >= 23 {
			lines = append(lines, "")
		}
		lines = append(lines, footer...)
	}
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

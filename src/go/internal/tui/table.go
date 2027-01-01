package tui

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"lightkeeper/internal/model"
	"lightkeeper/internal/project"
)

type Row struct {
	model.Target
	Port   int
	Group  *Group
	child  bool
	pinned bool
}

func (r Row) key() string {
	if r.Group != nil {
		return r.groupKey()
	}
	return fmt.Sprintf("%s/%d", r.ID, r.Port)
}

var portSorts = [...]string{"port", "memory", "stops", "owner", "process"}
var portFilters = [...]string{"All", "Scheduled", "No limit", "Protected", "Pinned"}

type portView struct {
	pins               map[project.PortPin]bool
	order, filterIndex int
	descending         bool
}

func (v portView) allows(t model.Target) bool {
	switch portFilters[v.filterIndex] {
	case "Scheduled":
		return t.Schedule.Deadline != nil
	case "No limit":
		return t.Protected == nil && t.Schedule.Deadline == nil
	case "Protected":
		return t.Protected != nil
	}
	return true
}

func Rows(s model.Snapshot) []Row { return portView{}.rows(s, "") }

func (v portView) rows(s model.Snapshot, query string) []Row {
	var rows []Row
	q := strings.TrimPrefix(strings.ToLower(strings.TrimSpace(query)), ":")
	for _, t := range s.Targets {
		if !v.allows(t) {
			continue
		}
		for _, p := range t.Ports() {
			pinned := v.pins[project.ListenerPin(t, p)]
			if portFilters[v.filterIndex] == "Pinned" && !pinned {
				continue
			}
			if q != "" && !strings.Contains(strings.ToLower(fmt.Sprint(p, " ", t.PID, " ", t.Owner, " ", model.Value(t.Root), " ", t.Executable, " ", t.Exec(), " ", model.Value(t.Branch))), q) {
				continue
			}
			rows = append(rows, Row{Target: t, Port: p, pinned: pinned})
		}
	}
	v.sortRows(rows)
	return rows
}

func (v portView) sortRows(rows []Row) {
	slices.SortFunc(rows, func(a, b Row) int {
		if order := comparePins(a.pinned, b.pinned); order != 0 {
			return order
		}
		field := portSorts[v.order]
		if field == "memory" && (a.RSS == nil) != (b.RSS == nil) {
			if a.RSS == nil {
				return 1
			}
			return -1
		}
		if field == "stops" && (a.Schedule.Deadline == nil) != (b.Schedule.Deadline == nil) {
			if a.Schedule.Deadline == nil {
				return 1
			}
			return -1
		}
		if v.descending {
			a, b = b, a
		}
		switch field {
		case "memory":
			if a.RSS != nil && *a.RSS != *b.RSS {
				return cmp.Compare(*a.RSS, *b.RSS)
			}
		case "stops":
			x, y := a.Schedule.Deadline, b.Schedule.Deadline
			if x != nil && !x.Equal(*y) {
				return x.Compare(*y)
			}
		case "owner":
			if c := compareText(a.Owner, b.Owner); c != 0 {
				return c
			}
		case "process":
			if c := compareText(a.processName(), b.processName()); c != 0 {
				return c
			}
		}
		if a.Port != b.Port {
			return cmp.Compare(a.Port, b.Port)
		}
		return cmp.Compare(a.key(), b.key())
	})
}

func (r Row) processName() string {
	if r.Group != nil {
		return r.Owner
	}
	return r.Executable
}

func axis(n int) string {
	a := []byte(space(n))
	copy(a, "now")
	copy(a[n-3:], "90m")
	if n >= 15 {
		for j := 1; j <= 2; j++ {
			copy(a[int(math.Round(float64(n-1)*float64(j)/3))-1:], strconv.Itoa(j*30))
		}
	}
	return string(a)
}

func (m *state) track(t Row, n int, back string) string {
	draw := func(s, color string) string { return m.paint.style(s, color, back, false) }
	d := t.Schedule.Deadline
	if d == nil {
		tail := "∞"
		if t.Protected != nil {
			tail = "◇"
		}
		return draw(strings.Repeat("┄", n-1), line) + draw(tail, m.tone(t))
	}
	ratio := d.Sub(m.now).Minutes() / 90
	end := int(math.Round(max(0, min(1, ratio)) * float64(n-1)))
	mark := "●"
	if ratio > 1 {
		mark = "›"
	}
	colors := []string{"#277899", "#329BBC", "#54CBE6"}
	if t.Schedule.Mode == "curfew" {
		colors = []string{"#7053AB", "#9273D0", "#AC88F1"}
	}
	var s strings.Builder
	for i, col := range colors {
		if m.paint.low || t.dueSoon(m.now) {
			col = m.tone(t)
		}
		s.WriteString(draw(strings.Repeat("━", end*(i+1)/3-end*i/3), col))
	}
	return s.String() + draw(mark, m.tone(t)) + draw(strings.Repeat("┄", n-1-end), line)
}

// Long executables get a continuation line below the listener, including
// when the terminal is too narrow for a process column.
func (m *state) processLines(r Row, proc int) []string {
	if !m.fullProcess || r.Group != nil || r.Executable == "" || width(r.Executable) < proc {
		return nil
	}
	return strings.Split(ansi.Hardwrap(r.Executable, m.w-8, true), "\n")
}

func (m *state) processHeight(r Row, proc int) int {
	return 1 + len(m.processLines(r, proc))
}

// Count screen lines, keeping the selected listener and its name together.
func (m *state) visibleRows(n, proc int) (int, int) {
	if !m.fullProcess || len(m.rows) == 0 {
		start := min(max(0, m.idx-n/2), max(0, len(m.rows)-n))
		return start, min(start+n, len(m.rows))
	}
	start, end := m.idx, m.idx+1
	left := n - m.processHeight(m.sel(), proc)
	for start > 0 && left > n/2 {
		h := m.processHeight(m.rows[start-1], proc)
		if h > left {
			break
		}
		left -= h
		start--
	}
	for end < len(m.rows) && left > 0 {
		h := m.processHeight(m.rows[end], proc)
		if h > left {
			break
		}
		left -= h
		end++
	}
	for start > 0 && left > 0 {
		h := m.processHeight(m.rows[start-1], proc)
		if h > left {
			break
		}
		left -= h
		start--
	}
	return start, end
}

type tableColumns struct{ process, memory, owner, uptime, timeline int }

func (m *state) columns() tableColumns {
	w := m.w
	proc, ram, name := 0, 0, 12
	if w >= 61 {
		ram = 8
	}
	if w >= 78 {
		proc = 10
	}
	if w >= 92 {
		proc = 15
		name = 16
	}
	if w >= 120 {
		name = 22
	}
	track := w - 4 - 2 - 7 - name - proc - ram - 2 - 11
	uptime := 0
	if w >= 60 {
		uptime = 8
		track -= uptime
	}
	if track < 8 {
		name -= 8 - track
		track = 8
	}
	if m.fullProcess {
		// Borrow room from the timeline while keeping its scale legible.
		limit := proc + track - 12
		if limit >= 9 {
			next := max(9, proc)
			for _, r := range m.rows {
				// Names that need another line shouldn't shrink the timeline.
				if need := width(r.Executable) + 1; need <= limit {
					next = max(next, need)
				}
			}
			track -= next - proc
			proc = next
		}
	}
	return tableColumns{proc, ram, name, uptime, track}
}

func (m *state) table(n int, cols tableColumns) []string {
	proc, ram, name, track := cols.process, cols.memory, cols.owner, cols.timeline
	w := m.w
	order := portSorts[m.order] + sortArrow(m.descending)
	group, query := "", m.query
	if m.grouped {
		group = "project"
	}
	if m.mode == "find" {
		query = ""
	}
	start, end := m.visibleRows(n, proc)
	if end-start < len(m.rows) && (!m.grouped || w >= 60) {
		order = fmt.Sprintf("%d–%d/%d · %s", start+1, end, len(m.rows), order)
	}
	header := m.viewTop("Ports · "+filterLabel(portFilters[m.filterIndex]), group, query, order, "")
	lines := []string{header, m.box(m.c("  "+pad("PORT", 7)+pad("OWNER", name)+pad("PROCESS", proc)+pad("RSS", ram)+pad("UPTIME", cols.uptime)+axis(track)+"  STOPS", dim), w), m.box(m.c(strings.Repeat("─", w-4), line), w)}
	for i := start; i < end; i++ {
		t := m.rows[i]
		back, mark, prefix := bg, " ", " "
		active := i == m.idx
		if active {
			back, mark = sel, "›"
		}
		cell := func(s, color string, n int) string {
			if n == 0 {
				return ""
			}
			return m.paint.style(pad(s, n-1)+" ", color, back, active && (color == fg || color == mint))
		}
		extra := m.processLines(t, proc)
		var identity, status string
		if g := t.Group; g != nil {
			fold := groupPrefix(m.folds.open(t.key()), t.pinned)
			count := g.portCount()
			if proc == 0 {
				count = fmt.Sprintf("(%d)", len(g.Ports))
			}
			processes := fmt.Sprintf("%d procs", g.Processes)
			if g.Processes == 1 {
				processes = "1 proc"
			}
			procWidth := min(proc, width(processes)+1)
			ownerWidth := 7 + name + proc - procWidth - width(count) - 1
			if g.Members[0].protectedApp() && width(fold+t.Owner) >= ownerWidth {
				// Keep the app name visible in compact terminals. Process
				// counts remain available in the inspector.
				ownerWidth += procWidth
				procWidth = 0
			}
			identity = cell(fold+t.Owner, purple, ownerWidth) + cell(count, mint, width(count)+1) + cell(processes, dim, procWidth)
			status = m.paint.style(space(track+2+11), dim, back, false)
		} else {
			label := t.stopLabel(m.now)
			if m.stopping(t.ID) {
				label = "Stopping…"
			}
			if len(label) > 11 {
				label = strings.TrimSuffix(label, " left")
			}
			status = m.track(t, track, back) + m.paint.style("  "+pad(label, 11), m.tone(t), back, active)
			port := fmt.Sprintf(":%d", t.Port)
			if t.child {
				prefix = "│"
				if len(port) < 6 {
					port = " " + port
				}
			}
			process := t.Executable
			if t.child && t.protectedApp() {
				t.Owner = fmt.Sprintf("PID %d", t.PID)
				if len(extra) > 0 {
					process = ""
				}
			} else if len(extra) > 0 {
				process = fmt.Sprintf("PID %d", t.PID)
				if len(process) >= proc {
					process = fmt.Sprintf("#%d", t.PID)
				}
			}
			if t.NetworkBound(t.Port) {
				prefix = "*"
			}
			if t.pinned {
				t.Owner = "★ " + t.Owner
			}
			identity = cell(port, m.tone(t), 7) + cell(t.Owner, fg, name) + cell(process, "#ADC1E2", proc)
		}
		uptime := ""
		if cols.uptime > 0 && t.Group == nil {
			uptime = t.ShortUptime(m.now)
		}
		row := m.paint.style(mark+prefix, cyan, back, active) + identity + cell(strings.Replace(t.Memory(), " MiB", "M", 1), dim, ram) + cell(uptime, dim, cols.uptime) + status
		border := m.c("│", line)
		margin := m.paint.style(" ", fg, back, false)
		lines = append(lines, border+margin+row+margin+border)
		for _, part := range extra {
			if len(lines) >= n+3 {
				break
			}
			prefix := "    "
			if t.child {
				prefix = " │  "
			}
			if proc > 0 && width(part) <= w-4-(2+7+name) {
				prefix += space(2 + 7 + name - 4)
			}
			text := m.paint.style(prefix+pad(part, w-4-width(prefix)), "#ADC1E2", back, active)
			lines = append(lines, border+margin+text+margin+border)
		}
	}
	if len(m.rows) == 0 {
		msg := "No matching ports · Esc clears filter"
		if m.hideProtected && m.filterIndex == 0 {
			msg = "No matches · h shows protected ports"
			if len(m.list.Targets) == 0 {
				msg = "All ports protected · h shows them"
			}
		}
		if len(m.s.Targets) == 0 {
			msg = "No listening ports found"
			if m.s.Schema == 0 {
				msg = m.status + " · waiting for listener data"
			}
		}
		lines = append(lines, m.box(m.c(msg, dim), w))
	}
	return append(lines, m.bottom(w))
}

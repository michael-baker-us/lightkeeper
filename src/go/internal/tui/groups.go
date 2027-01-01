package tui

import (
	"fmt"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"lightkeeper/internal/model"
)

// Group is a presentation-only summary. Only Members have actionable target IDs.
type Group struct {
	Members                     []Row
	Ports                       []int
	Processes, Timed, Protected int
	partialRSS                  bool
}

func (r Row) protectedApp() bool {
	return r.Protected != nil && r.ApplicationID != ""
}

func (r Row) groupKey() string {
	if r.Group != nil {
		return r.Group.Members[0].groupKey()
	}
	if r.protectedApp() {
		return "app:" + r.ApplicationID
	}
	if r.Root != nil && *r.Root != "" {
		return "repo:" + *r.Root
	}
	return "process:" + r.ID
}

func (g *Group) PortList() string {
	// Compress runs of at least three consecutive ports without hiding gaps.
	var ports []string
	for i := 0; i < len(g.Ports); {
		j := i + 1
		for j < len(g.Ports) && g.Ports[j] == g.Ports[j-1]+1 {
			j++
		}
		if j-i >= 3 {
			ports = append(ports, fmt.Sprintf("%d-%d", g.Ports[i], g.Ports[j-1]))
		} else {
			for _, p := range g.Ports[i:j] {
				ports = append(ports, strconv.Itoa(p))
			}
		}
		i = j
	}
	return strings.Join(ports, ", ")
}

func (g *Group) portCount() string {
	if len(g.Ports) == 1 {
		return "1 port"
	}
	return fmt.Sprintf("%d ports", len(g.Ports))
}

func (r Row) Memory() string {
	value := r.Target.Memory()
	if r.Group != nil && r.Group.partialRSS && r.RSS != nil {
		return value + "+"
	}
	return value
}

// GroupedRows groups only matching listeners. Both summaries and their members
// use the active sort. A worktree with a single match stays a normal listener.
func GroupedRows(s model.Snapshot) []Row { return portView{}.groups(s, "") }

func (v portView) groups(s model.Snapshot, query string) []Row {
	rows := v.rows(s, query)
	buckets := make(map[string][]Row)
	for _, r := range rows {
		key := r.groupKey()
		buckets[key] = append(buckets[key], r)
	}
	result := make([]Row, 0, len(buckets))
	for _, members := range buckets {
		if len(members) == 1 {
			result = append(result, members[0])
			continue
		}
		g := &Group{Members: members}
		// Never copy a member's identity into a summary. The schedule is
		// the earliest stop, used for sorting and the group inspector.
		first := members[0]
		owner, root := first.Owner, first.Root
		if first.protectedApp() {
			// A helper's working directory does not describe its parent app.
			root = nil
		} else if root != nil && *root != "" {
			name := filepath.Base(*root)
			if !strings.EqualFold(owner, name) {
				owner = name
			}
		}
		header := Row{Group: g, Target: model.Target{Owner: owner, Root: root}}
		seen := make(map[string]bool)
		for i, member := range members {
			members[i].child = true
			header.pinned = header.pinned || member.pinned
			g.Ports = append(g.Ports, member.Port)
			if seen[member.ID] {
				continue
			}
			seen[member.ID] = true
			if member.RSS != nil {
				if header.RSS == nil {
					header.RSS = new(uint64)
				}
				*header.RSS += *member.RSS
			} else {
				g.partialRSS = true
			}
			if member.Protected != nil {
				g.Protected++
			}
			if d := member.Schedule.Deadline; d != nil {
				g.Timed++
				if header.Schedule.Deadline == nil || d.Before(*header.Schedule.Deadline) {
					header.Schedule = member.Schedule
				}
			}
		}
		g.Processes = len(seen)
		if g.Protected == g.Processes {
			header.Protected = first.Protected
		}
		slices.Sort(g.Ports)
		g.Ports = slices.Compact(g.Ports)
		header.Port = g.Ports[0]
		result = append(result, header)
	}
	v.sortRows(result)
	return result
}

func (m *state) groupedRows(query string) []Row {
	var rows []Row
	for _, r := range m.portView.groups(m.list, query) {
		rows = append(rows, r)
		if r.Group != nil && m.folds.open(r.key()) {
			rows = append(rows, r.Group.Members...)
		}
	}
	return rows
}

func (m *state) fold(open bool) {
	r := m.sel()
	if r.Group == nil && !r.child {
		return
	}
	m.clear()
	m.folds.set(r.groupKey(), open)
	m.filter()
}

func (m *state) groupPanel(r Row, budget int) []string {
	g := r.Group
	w := m.w
	title := r.Owner + " · " + g.portCount()
	if budget < 6 {
		return []string{m.c(" "+title+" · "+g.PortList(), mint)}
	}
	next := "None"
	if d := r.Schedule.Deadline; d != nil {
		next = model.When(m.now, *d) + " · " + model.Left(d.Sub(m.now)) + " left"
	}
	source, path := "Source", r.Path()
	if g.Members[0].protectedApp() {
		var pids []int
		for _, member := range g.Members {
			pids = append(pids, member.PID)
		}
		slices.Sort(pids)
		var labels []string
		for _, pid := range slices.Compact(pids) {
			labels = append(labels, strconv.Itoa(pid))
		}
		source, path = "PIDs", strings.Join(labels, ", ")
	} else if r.Root == nil || *r.Root == "" {
		path = fmt.Sprintf("%s · PID %d", g.Members[0].Executable, g.Members[0].PID)
	}
	info := func(k, v, col string) string { return m.box(m.c(pad(k, 10), dim)+m.c(v, col), w) }
	return []string{
		m.top(title, r.Memory(), w),
		info(source, path, fg),
		info("Ports", g.PortList(), mint),
		info("Processes", fmt.Sprintf("%d total · %d timed · %d protected", g.Processes, g.Timed, g.Protected), fg),
		info("Next stop", next, m.tone(r)),
		m.bottom(w),
	}
}

func (r Row) stopLabel(now time.Time) string {
	label := r.Label(now)
	if r.dueSoon(now) {
		remaining := r.Schedule.Deadline.Sub(now)
		if remaining <= 0 {
			return "Due"
		}
		seconds := int((remaining + time.Second - 1) / time.Second)
		label = fmt.Sprintf("%d:%02d left", seconds/60, seconds%60)
	}
	return label
}

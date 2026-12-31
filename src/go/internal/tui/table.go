package tui

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"portside/internal/model"
)

type Row struct {
	model.Target
	Port int
}

func (r Row) key() string { return fmt.Sprintf("%s/%d", r.ID, r.Port) }
func Rows(s model.Snapshot, query string, order int) []Row {
	var rows []Row
	q := strings.TrimPrefix(strings.ToLower(query), ":")
	for _, t := range s.Targets {
		for _, p := range t.Ports() {
			if q != "" && !strings.Contains(strings.ToLower(fmt.Sprint(p, " ", t.PID, " ", t.Owner, " ", t.Executable, " ", t.Exec(), " ", model.Value(t.Branch))), q) {
				continue
			}
			rows = append(rows, Row{t, p})
		}
	}
	slices.SortFunc(rows, func(a, b Row) int {
		if order == 1 {
			if a.RSS == nil && b.RSS != nil {
				return 1
			}
			if b.RSS == nil && a.RSS != nil {
				return -1
			}
			if a.RSS != nil && *a.RSS != *b.RSS {
				return cmp.Compare(*b.RSS, *a.RSS)
			}
		} else if order == 2 {
			x, y := a.Schedule.Deadline, b.Schedule.Deadline
			if x == nil && y != nil {
				return 1
			}
			if x != nil && y == nil {
				return -1
			}
			if x != nil && !x.Equal(*y) {
				return x.Compare(*y)
			}
		}
		return cmp.Or(cmp.Compare(a.Port, b.Port), cmp.Compare(a.ID, b.ID))
	})
	return rows
}

func axis(n int) string {
	a := []byte(space(n))
	copy(a, "now")
	copy(a[n-3:], "90m")
	if n >= 17 {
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
		return draw(strings.Repeat("┄", n-1), line) + draw(tail, tone(t))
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
		if m.paint.low {
			col = tone(t)
		}
		s.WriteString(draw(strings.Repeat("━", end*(i+1)/3-end*i/3), col))
	}
	return s.String() + draw(mark, tone(t)) + draw(strings.Repeat("┄", n-1-end), line)
}

func (m *state) table(n int) []string {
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
	if track < 8 {
		name -= 8 - track
		track = 8
	}
	order := []string{"port", "memory", "expiry"}[m.order]
	title := "Listeners"
	if m.query != "" {
		title += " / " + m.query
	}
	start := min(max(0, m.idx-n/2), max(0, len(m.rows)-n))
	if len(m.rows) > n {
		order = fmt.Sprintf("%d–%d/%d · %s", start+1, start+n, len(m.rows), order)
	}
	lines := []string{m.top(title, "sort "+order, w), m.box(m.c("  "+pad("PORT", 7)+pad("PROJECT", name)+pad("PROCESS", proc)+pad("RSS", ram)+axis(track)+"  STOP", dim), w), m.box(m.c(strings.Repeat("─", w-4), line), w)}
	for i := start; i < min(start+n, len(m.rows)); i++ {
		t := m.rows[i]
		back, mark := bg, "  "
		active := i == m.idx
		if active {
			back, mark = sel, "› "
		}
		cell := func(s, color string, n int) string {
			if n == 0 {
				return ""
			}
			return m.paint.style(pad(s, n-1)+" ", color, back, active && (color == fg || color == mint))
		}
		label := t.Label(m.now)
		if len(label) > 11 {
			label = strings.TrimSuffix(label, " left")
		}
		row := m.paint.style(mark, cyan, back, active) + cell(fmt.Sprintf(":%d", t.Port), mint, 7) + cell(t.Owner, fg, name) + cell(t.Executable, "#ADC1E2", proc) + cell(strings.Replace(t.Memory(), " MiB", "M", 1), dim, ram) + m.track(t, track, back) + m.paint.style("  "+pad(label, 11), tone(t), back, active)
		lines = append(lines, m.c("│", line)+m.paint.style(" ", fg, back, false)+row+m.paint.style(" ", fg, back, false)+m.c("│", line))
	}
	if len(m.rows) == 0 {
		msg := "No matching ports · Esc clears filter"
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

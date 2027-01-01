package tui

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/charmbracelet/x/ansi"
)

func (m *state) sample() {
	t := m.sel()
	if t.Group != nil {
		return
	}
	if t.ID != m.historyID {
		m.historyID = t.ID
		m.samples = nil
		m.sampleAt = time.Time{}
		if m.sim != nil && t.RSS != nil {
			for i := 0; i < 59; i++ {
				x := float64(i)
				v := .94 + .038*math.Sin(x*.52) + .023*math.Cos(x*1.8) + .23*math.Exp(-math.Pow((x-15)/2.4, 2)) + .16*math.Exp(-math.Pow((x-33)/3.3, 2))
				m.samples = append(m.samples, int(v*float64(*t.RSS>>20)))
			}
		}
	}
	if m.frozen || t.RSS == nil || m.s.At.Sub(m.sampleAt) < 1900*time.Millisecond {
		return
	}
	if !m.sampleAt.IsZero() {
		for n := min(60, int(m.s.At.Sub(m.sampleAt).Seconds()/2+.5)-1); n > 0; n-- {
			m.samples = append(m.samples, -1)
		}
	}
	m.sampleAt = m.s.At
	v := int(*t.RSS >> 20)
	if m.sim != nil {
		v += int(9 * math.Sin(float64(m.s.At.Unix()%60)*.55))
	}
	m.samples = append(m.samples, v)
	if len(m.samples) > 60 {
		m.samples = m.samples[len(m.samples)-60:]
	}
}

func (m *state) graph(w, h int) []string {
	t := m.sel()
	title := "Memory"
	if m.frozen {
		title += " · paused"
	}
	out := []string{m.top(title, t.Memory(), w)}
	lo, hi := math.MaxInt, 0
	for _, v := range m.samples {
		if v >= 0 {
			lo = min(lo, v)
			hi = max(hi, v)
		}
	}
	if lo > hi {
		lo = 0
	}
	lo = max(0, lo-max(1, (hi-lo)/8))
	cols := min(w-4, 60)
	for y := h - 1; y >= 0; y-- {
		var bars strings.Builder
		bars.WriteString(space(w - 4 - cols))
		for x := 0; x < cols; x++ {
			idx := len(m.samples) - 60 + int(math.Round(float64(x)*59/float64(cols-1)))
			if idx < 0 || m.samples[idx] < 0 {
				bars.WriteByte(' ')
				continue
			}
			level := min(8, max(0, int(math.Round(float64((m.samples[idx]-lo)*h*8)/float64(max(1, hi-lo))))-8*y))
			glyphs := " ▁▂▃▄▅▆▇█"
			if m.paint.ascii {
				glyphs = " .:-=+*#@"
			}
			bars.WriteRune([]rune(glyphs)[level])
		}
		out = append(out, m.box(m.c(bars.String(), []string{"#287E9D", "#389DBE", "#54CBE6", mint}[min(3, y)]), w))
	}
	text := fmt.Sprintf("−2m   %d–%d MiB   peak %d", lo, hi, hi)
	if len(m.samples) == 0 {
		text = "−2m   No samples"
	}
	return append(out, m.box(m.c(m.span(text, "now", w-4), dim), w), m.bottom(w))
}

func (m *state) panels(budget int) []string {
	t := m.sel()
	if t.Group != nil && budget > 0 {
		return m.groupPanel(t, budget)
	}
	if t.ID == "" || budget < 1 {
		return nil
	}
	title := fmt.Sprintf("%s :%d", t.Owner, t.Port)
	if t.NetworkBound(t.Port) {
		title += " · * Network"
	}
	if budget < 7 {
		line := title + " · " + t.Memory() + " · " + t.Limit(m.now)
		if t.Started != nil && width(line)+width(t.ShortUptime(m.now))+7 <= m.w {
			line += " · Up " + t.ShortUptime(m.now)
		}
		return []string{m.c(" "+line, mint)}
	}
	w := m.w
	if w >= 75 && m.mode != "detail" {
		w = (w - 1) / 2
	}
	extra := ""
	if w == m.w {
		extra = t.Memory()
	}
	out := []string{m.top(title, extra, w)}
	add := func(k, v, col string) {
		out = append(out, m.box(m.c(pad(k, 8), dim)+m.c(strings.TrimSpace(pad(v, w-12)), col), w))
	}
	branch := "—"
	if t.Branch != nil {
		branch = *t.Branch
	}
	add("Branch", branch, purple)
	add("Path", t.Path(), fg)
	exec := t.Exec()
	if m.fullProcess && width(exec) > w-12 {
		for i, part := range strings.Split(ansi.Hardwrap(exec, w-12, true), "\n") {
			label := ""
			if i == 0 {
				label = "Exec"
			}
			add(label, part, fg)
		}
	} else {
		add("Exec", exec, fg)
	}
	pid := fmt.Sprintf("%d   Up %s", t.PID, t.ShortUptime(m.now))
	if m.mode == "detail" && t.Started != nil {
		start := "   Started " + t.Started.In(m.now.Location()).Format("2006-01-02 15:04:05")
		if width(pid+start) <= w-12 {
			pid += start
		}
	}
	add("PID", pid, fg)
	add("Stops", t.Limit(m.now), m.tone(t))
	if m.mode == "detail" {
		add("Ports", t.Scope(), mint)
		add("TCP", t.Addresses(), cyan)
		add("RSS", t.Memory(), fg)
		if t.CWD != nil {
			add("CWD", *t.CWD, fg)
		}
	}
	out = append(out, m.bottom(w))
	if w != m.w {
		g := m.graph(m.w-w-1, len(out)-3)
		for i := range out {
			out[i] += " " + g[i]
		}
	} else if budget >= 12 && m.mode != "detail" {
		out = append(out, m.graph(w, min(4, budget-10))...)
	}
	return out
}

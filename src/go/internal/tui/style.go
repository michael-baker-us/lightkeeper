package tui

import (
	"os"
	"strings"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"
)

const (
	bg     = "#10131E"
	fg     = "#E2E7F5"
	dim    = "#98A6C0"
	line   = "#485572"
	sel    = "#23344C"
	purple = "#C1A4FF"
	mint   = "#71E4BC"
	gold   = "#FFCD85"
	cyan   = "#65DCF5"
	red    = "#FF8997"
)

type palette struct {
	profile           colorprofile.Profile
	plain, ascii, low bool
}

func colors() palette {
	_, off := os.LookupEnv("NO_COLOR")
	profile := colorprofile.Detect(os.Stdout, os.Environ())
	return palette{profile, off || profile < colorprofile.ANSI, os.Getenv("LIGHTKEEPER_ASCII") != "" || os.Getenv("PORTSIDE_ASCII") != "" || os.Getenv("LC_ALL") == "C", profile == colorprofile.ANSI}
}

func (p palette) style(text, color, back string, bold bool) string {
	if p.plain || p.profile == 0 || text == "" {
		return text
	}
	s := lipgloss.NewStyle().Bold(bold)
	if p.low {
		if back == sel {
			s = s.Reverse(true)
		}
		if c := map[string]string{purple: "5", mint: "2", gold: "3", cyan: "6", red: "1"}[color]; c != "" {
			s = s.Foreground(lipgloss.Color(c))
		}
	} else {
		s = s.Foreground(lipgloss.Color(color)).Background(lipgloss.Color(back))
	}
	return s.Render(text)
}

var ascii = strings.NewReplacer("★", "+", "▸", ">", "▾", "v", "╭", "+", "╮", "+", "╰", "+", "╯", "+", "│", "|", "─", "-", "━", "=", "●", "o", "┄", ".", "∞", "~", "◇", "#", "›", ">", "◐", "@", "…", ".", "·", ".", "—", "-", "–", "-", "↑", "^", "↓", "v", "▏", "|", "→", ">", "←", "<", "−", "-")

func width(s string) int { return lipgloss.Width(s) }
func pad(s string, n int) string {
	if n <= 0 {
		return ""
	}
	if width(s) > n {
		s = ansi.Truncate(s, n, "…")
	}
	return s + strings.Repeat(" ", max(0, n-width(s)))
}

func space(n int) string                        { return strings.Repeat(" ", max(0, n)) }
func (m *state) c(s, color string) string       { return m.paint.style(s, color, bg, false) }
func (m *state) badge(s, color string) string   { return m.paint.style(" "+s+" ", bg, color, true) }
func (m *state) span(a, b string, n int) string { return pad(a, max(0, n-width(b))) + b }
func (m *state) top(title, right string, w int) string {
	if right != "" {
		right = " " + right + " "
	}
	title = " " + strings.TrimSpace(pad(title, w-width(right)-6)) + " "
	return m.c("╭─", line) + m.paint.style(title, purple, bg, true) + m.c(strings.Repeat("─", max(0, w-4-width(title+right))), line) + m.c(right, dim) + m.c("─╮", line)
}

func (m *state) bottom(w int) string { return m.c("╰"+strings.Repeat("─", w-2)+"╯", line) }
func (m *state) box(s string, n int) string {
	return m.c("│", line) + " " + pad(s, n-4) + " " + m.c("│", line)
}

func (m *state) tone(t Row) string {
	if m.stopping(t.ID) {
		return purple
	}
	if t.Protected != nil {
		return gold
	}
	if t.dueSoon(m.now) {
		return red
	}
	switch t.Schedule.Mode {
	case "lease":
		return cyan
	case "curfew":
		return purple
	}
	return mint
}

func (r Row) dueSoon(now time.Time) bool {
	return r.Protected == nil && r.Schedule.Deadline != nil && r.Schedule.Deadline.Sub(now) <= 2*time.Minute
}

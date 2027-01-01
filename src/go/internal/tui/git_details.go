package tui

import (
	"fmt"
	"time"

	tea "charm.land/bubbletea/v2"
	"lightkeeper/internal/model"
	"lightkeeper/internal/project"
)

// Keep just the last inspection, and drop it on workspace refresh.
type gitInspection struct {
	name, path, branch string
	open               bool
	offset             int
	header             []string
	files              []project.Change
}
type gitInspectionResult struct {
	target *gitInspection
	data   project.Details
	err    error
}

func (m *state) inspectProject(p project.Project) tea.Cmd {
	if d := m.work.inspection; d != nil && d.path == p.Path && d.branch == p.Branch {
		d.open = true
		return nil
	}
	d := &gitInspection{name: p.Name, path: p.Path, branch: p.Branch, open: true}
	m.work.inspection = d
	ctx, sim := m.ctx, m.sim != nil
	return func() tea.Msg {
		if sim {
			data := project.Details{Branch: p.Branch, Status: *p.Git}
			if p.Git.Latest != nil {
				data.Commits = []project.Commit{*p.Git.Latest}
			}
			if p.Git.Changed > 0 {
				data.Files = []project.Change{{Path: "README.md", Code: "M", Lines: &project.Lines{Added: 12, Removed: 4}}, {Path: "src/views/Overview.swift", Code: "M", Lines: &project.Lines{Added: 58, Removed: 16}}, {Path: "tests/OverviewTests.swift", Code: "?", ModifiedAt: p.Git.LastEdit}}
				data.Total = &project.Lines{Added: 70, Removed: 20}
			}
			return gitInspectionResult{target: d, data: data}
		}
		data, err := project.ReadDetails(ctx, p.Path)
		return gitInspectionResult{d, data, err}
	}
}

func (d *gitInspection) setResult(v gitInspectionResult, now time.Time) {
	data := v.data
	if v.err != nil {
		d.header = []string{model.Clean(v.err.Error())}
		return
	}
	if data.Branch != d.branch {
		d.header = []string{"Branch changed · r refreshes Projects"}
		return
	}
	g := data.Status
	d.header = []string{data.Branch + " · " + g.Sync()}
	if r := g.Remote; r != nil {
		d.header = append(d.header, r.Name+" · "+r.Destination)
	}
	if data.Warning != "" {
		d.header = append(d.header, data.Warning)
	}
	if len(data.Commits) > 0 {
		d.header = append(d.header, "Recent commits")
		for _, c := range data.Commits {
			d.header = append(d.header, "  "+c.Hash+"  "+c.Age(now)+"  "+c.Subject+" · "+c.Author)
		}
	}
	summary := fmt.Sprintf("Changed files · %d", len(data.Files))
	if data.Total != nil {
		summary += fmt.Sprintf("   +%d −%d tracked lines", data.Total.Added, data.Total.Removed)
	}
	d.header = append(d.header, summary)
	d.files = data.Files
}
func (d *gitInspection) scroll(delta, h int) {
	d.offset = min(max(0, d.offset+delta), max(0, len(d.header)+len(d.files)-(h-5)))
}
func (m *state) gitLines(d *gitInspection) []string {
	d.scroll(0, m.h)
	lines := []string{m.top(d.name, "Git details", m.w)}
	if d.header == nil {
		lines = append(lines, m.box("Reading local worktree…", m.w))
	}
	total := len(d.header) + len(d.files)
	for i := d.offset; i < min(total, d.offset+m.h-5); i++ {
		var label string
		color := fg
		if i < len(d.header) {
			label = d.header[i]
			if i == 0 || i == len(d.header)-1 || label == "Recent commits" {
				color = cyan
			}
		} else {
			f := d.files[i-len(d.header)]
			label = f.Label()
			if f.ModifiedAt != nil {
				age := project.Age(*f.ModifiedAt, m.now)
				if f.SizeBytes != nil {
					age = project.FormatSize(*f.SizeBytes) + " · " + age
				}
				if width(label+age)+6 <= m.w {
					label = pad(label, m.w-4-width(age)) + age
				}
			}
			if f.Code == "!" {
				color = red
			}
		}
		lines = append(lines, m.box(m.c(label, color), m.w))
	}
	commands := " ↑↓ scroll  d back  r refresh  Tab ports  q quit"
	if m.w < 50 {
		commands = " ↑↓ scroll  d back  r refresh  q quit"
	}
	lines = append(lines, m.bottom(m.w), m.c(" "+d.path, dim), m.c(commands, cyan))
	return lines
}

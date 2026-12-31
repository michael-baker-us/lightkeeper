package tui

import (
	"context"
	"os"
	"time"

	tea "charm.land/bubbletea/v2"

	"portside/internal/demo"
	"portside/internal/model"
)

type Read func(context.Context) (model.Snapshot, string, error)
type Write func(model.Request) *model.Fault
type refresh struct {
	s     model.Snapshot
	state string
	err   error
}

type done struct{ message string }
type tick time.Time
type state struct {
	ctx                                       context.Context
	sim                                       *demo.Demo
	read                                      Read
	write                                     Write
	s                                         model.Snapshot
	now                                       time.Time
	last                                      time.Time
	location                                  *time.Location
	rows                                      []Row
	grouped, fullProcess                      bool
	expanded                                  map[string]bool
	member                                    string
	idx, order, w, h                          int
	status, mode, input, query, prior, notice string
	until                                     time.Time
	draft                                     model.Request
	busy, reading, frozen                     bool
	samples                                   []int
	historyID                                 string
	sampleAt                                  time.Time
	paint                                     palette
}

func Run(ctx context.Context, sim *demo.Demo, read Read, write Write, grouped, fullProcess bool) error {
	m := &state{ctx: ctx, grouped: grouped, fullProcess: fullProcess, sim: sim, read: read, write: write, paint: colors(), status: "SCANNING", now: time.Now(), last: time.Now()}
	if sim != nil {
		m.accept(sim.S, "DEMO")
		m.selectRow("demo-snowshift/5173")
		m.sample()
	}
	_, e := tea.NewProgram(m,
		tea.WithFPS(30), tea.WithContext(ctx),
		tea.WithFilter(skipUnchangedSize),
		tea.WithOutput(dashboardOutput{os.Stdout}),
	).Run()
	if e == tea.ErrInterrupted {
		return nil
	}
	return e
}

func timer() tea.Cmd { return tea.Tick(time.Second, func(t time.Time) tea.Msg { return tick(t) }) }
func (m *state) scan() tea.Cmd {
	if m.sim != nil || m.reading {
		return nil
	}
	m.reading = true
	read, ctx := m.read, m.ctx
	return func() tea.Msg { s, state, err := read(ctx); return refresh{s, state, err} }
}

func (m *state) Init() tea.Cmd { return tea.Batch(timer(), m.scan()) }
func (m *state) sel() Row {
	if len(m.rows) == 0 {
		return Row{}
	}
	return m.rows[m.idx]
}

func (m *state) selectRow(key string) bool {
	m.idx = max(0, min(m.idx, len(m.rows)-1))
	for i, r := range m.rows {
		if r.key() == key {
			m.idx = i
			return true
		}
		if r.Group != nil && !m.expanded[r.key()] {
			for _, child := range r.Group.Members {
				if child.key() == key {
					m.member = key
					m.idx = i
					return true
				}
			}
		}
	}
	return false
}

func (m *state) filter() {
	old := m.sel()
	q := m.query
	if m.mode == "find" {
		q = m.input
	}
	if m.grouped {
		m.rows = m.groupedRows(q)
	} else {
		m.rows = Rows(m.s, q, m.order)
	}
	if m.selectRow(old.key()) || old.Group == nil {
		return
	}
	// A group may flatten or shrink to one visible listener. Prefer the
	// originally selected port, then any remaining member of that worktree.
	found := false
	for i, r := range m.rows {
		if r.groupKey() != old.key() {
			continue
		}
		if !found {
			m.idx, found = i, true
		}
		if r.key() == m.member {
			m.idx = i
			return
		}
	}
}

func (m *state) feedback(text string) { m.notice = text; m.until = m.now.Add(6 * time.Second) }
func (m *state) clear()               { m.mode = ""; m.input = ""; m.draft = model.Request{} }
func (m *state) accept(s model.Snapshot, status string) {
	if m.location == nil || m.s.Zone != s.Zone {
		m.location = s.Location()
	}
	m.now = s.At.In(m.location)
	if s.Source == "live" {
		m.now = time.Now().In(m.location)
	}
	if s.Notice != "" && s.Notice != m.s.Notice {
		m.feedback(s.Notice)
	}
	old := m.sel()
	m.status = status
	m.s = s
	m.filter()
	cur := m.sel()
	if m.draft.Target != "" && (cur.ID != m.draft.Target || cur.Revision != m.draft.Revision || !m.writable()) {
		m.clear()
		m.feedback("Target changed · review again")
	}
	if old.ID != cur.ID && m.mode == "detail" {
		m.clear()
	}
	m.sample()
}

func (m *state) writable() bool {
	return (m.sim != nil || m.status == "LIVE" && m.write != nil) && !m.s.Partial && !m.busy
}

func (m *state) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch v := msg.(type) {
	case tea.WindowSizeMsg:
		m.w = v.Width
		m.h = v.Height
	case tick:
		if m.sim != nil {
			dt := time.Time(v).Sub(m.last).Round(time.Second)
			m.last = time.Time(v)
			m.sim.Advance(max(time.Second, dt))
			m.accept(m.sim.S, "DEMO")
		} else {
			m.now = time.Now()
			if m.location != nil {
				m.now = m.now.In(m.location)
			}
			if m.now.Sub(m.last) >= 1900*time.Millisecond {
				m.last = m.now
				return m, tea.Batch(timer(), m.scan())
			}
		}
		return m, timer()
	case refresh:
		m.reading = false
		if v.err != nil {
			m.status = "STALE"
			m.clear()
			m.feedback(v.err.Error())
		} else {
			if v.state == "READ ONLY" && (m.status == "LIVE" || m.status == "STALE" && m.s.Sequence > 0) {
				m.status = "STALE"
				m.clear()
			} else {
				m.accept(v.s, v.state)
			}
		}
	case done:
		m.busy = false
		m.feedback(v.message)
		return m, m.scan()
	case tea.PasteMsg:
		if m.mode == "find" || m.mode == "lease" || m.mode == "at" {
			m.key(tea.KeyPressMsg{Text: v.Content})
		}
	case tea.KeyPressMsg:
		cmd := m.key(v)
		m.sample()
		return m, cmd
	}
	return m, nil
}

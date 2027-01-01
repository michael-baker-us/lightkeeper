package tui

import (
	"context"
	"os"
	"time"

	tea "charm.land/bubbletea/v2"

	"lightkeeper/internal/demo"
	"lightkeeper/internal/model"
	"lightkeeper/internal/project"
	"lightkeeper/internal/transport"
)

type Options struct {
	Grouped, FullProcess, ReadOnly, HideProtected bool
}

type Read func(ctx context.Context, startService bool) (model.Snapshot, string, error)
type Write func(model.Request) *model.Fault
type refresh struct {
	s     model.Snapshot
	state string
	err   error
}

type done struct{ message string }
type tick time.Time
type sweepTick struct{}
type state struct {
	portView
	sendingStop                               string
	sweepFrame                                int
	loadingPins                               bool
	tab                                       dashboardTab
	files                                     fileState
	folds                                     groupState
	work                                      workspaceState
	ctx                                       context.Context
	sim                                       *demo.Demo
	read                                      Read
	write                                     Write
	s                                         model.Snapshot
	list                                      model.Snapshot
	now                                       time.Time
	last                                      time.Time
	location                                  *time.Location
	rows                                      []Row
	grouped, fullProcess, hideProtected       bool
	readOnly, enablingLive                    bool
	member                                    string
	idx, w, h                                 int
	status, mode, input, query, prior, notice string
	until                                     time.Time
	draft                                     model.Request
	busy, reading, starting, frozen           bool
	samples                                   []int
	historyID                                 string
	sampleAt                                  time.Time
	paint                                     palette
}

func Run(ctx context.Context, sim *demo.Demo, read Read, write Write, opts Options) error {
	m := &state{
		ctx: ctx, sim: sim, read: read, write: write, paint: colors(),
		grouped: opts.Grouped, fullProcess: opts.FullProcess, readOnly: opts.ReadOnly,
		hideProtected: opts.HideProtected, work: newWorkspaceState(),
		status: "SCANNING", now: time.Now(), last: time.Now(),
	}
	if sim != nil {
		m.accept(sim.S, "DEMO")
		m.selectRow("demo-snowshift/5173")
		if m.sel().child {
			m.member = m.sel().key()
			m.selectRow(m.sel().groupKey())
		}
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

// Use one short-lived animation timer for all stops. It never triggers a
// service scan, advances demo time, or changes the normal dashboard clock.
const sweepFrames = 16

func (m *state) startSweep() tea.Cmd {
	if m.sweepFrame != 0 || !m.hasStopActivity() {
		return nil
	}
	m.sweepFrame = 1
	return nextSweepFrame()
}

func nextSweepFrame() tea.Cmd {
	return tea.Tick(80*time.Millisecond, func(time.Time) tea.Msg { return sweepTick{} })
}

func (m *state) scan() tea.Cmd {
	if m.sim != nil || m.reading {
		return nil
	}
	m.reading = true
	read, ctx := m.read, m.ctx
	start := m.enablingLive || m.status == "SCANNING" && !m.readOnly
	m.starting = start
	return func() tea.Msg { s, state, err := read(ctx, start); return refresh{s, state, err} }
}

func (m *state) Init() tea.Cmd {
	var warm tea.Cmd
	if m.sim == nil && !m.readOnly {
		ctx := m.ctx
		warm = func() tea.Msg {
			// A workspace request reports any discovery error in its own view.
			_, _ = project.Index(ctx, transport.Home(), false)
			return nil
		}
	}
	return tea.Batch(timer(), m.scan(), warm, m.loadPortPins(nil, false))
}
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
		if r.Group != nil && !m.folds.open(r.key()) {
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
	if m.mode == "find" && m.tab == portsTab {
		q = m.input
	}
	m.list = m.s
	if m.hideProtected {
		m.list = m.s.WithoutProtected()
	}
	if m.grouped {
		m.rows = m.groupedRows(q)
	} else {
		m.rows = m.portView.rows(m.list, q)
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
	if m.sendingStop != "" {
		if _, listening := s.Find(m.sendingStop); !listening {
			m.sendingStop = ""
		}
	}
	// Older services can keep reporting a stop until the final exit check.
	if len(s.Stopping) > 0 {
		var active []model.StopProgress
		for _, stop := range s.Stopping {
			if _, listening := s.Find(stop.Target); listening {
				active = append(active, stop)
			}
		}
		s.Stopping = active
	}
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
	return !m.readOnly && (m.sim != nil || m.status == "LIVE" && m.write != nil) && !m.s.Partial && !m.busy
}

func (m *state) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch v := msg.(type) {
	case tea.WindowSizeMsg:
		m.w = v.Width
		m.h = v.Height
	case sweepTick:
		if !m.hasStopActivity() {
			m.sweepFrame = 0
			return m, nil
		}
		m.sweepFrame = m.sweepFrame%sweepFrames + 1
		return m, nextSweepFrame()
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
		if !m.busy {
			m.sendingStop = ""
		}
		// A mode switch during passive discovery still needs its own start
		// attempt if that discovery found no service.
		if m.enablingLive && !m.starting && v.state == "READ ONLY" {
			return m, m.scan()
		}
		m.starting = false
		// A direct scan has no schedule data. Keep the last service snapshot
		// on disconnect and never unlock edits on an automatic reconnect.
		lost := v.state == "READ ONLY" && (m.status == "LIVE" || m.status == "STALE" && m.s.Sequence > 0)
		switch {
		case v.err != nil || lost:
			m.status = "STALE"
			m.readOnly = true
			if m.draft.Target != "" {
				m.clear()
			}
			if v.err != nil {
				m.feedback(v.err.Error())
			}
		case v.state != "LIVE" || v.s.Partial:
			m.readOnly = true
			m.accept(v.s, v.state)
		default:
			m.accept(v.s, v.state)
			if m.enablingLive && m.write != nil {
				m.readOnly = false
				m.feedback("Live · scheduling and stops enabled")
			}
		}
		if m.enablingLive && m.readOnly && v.err == nil && !v.s.Partial {
			m.feedback(v.s.Notice)
		}
		m.enablingLive = false
		if m.tab == projectsTab && !m.work.busy && !m.work.updated.IsZero() && !m.list.Partial && m.status != "STALE" {
			w := project.Workspace{Projects: m.work.items, Hidden: m.work.hidden, HiddenFolders: m.work.hiddenFolders}
			m.work.replace(w.WithListeners(m.list))
		}
		return m, m.startSweep()
	case portPinsResult:
		m.loadingPins = false
		if v.err != nil {
			// Keep the direct scan recovery hint visible when preferences are offline.
			if !m.readOnly {
				m.feedback(model.Clean(v.err.Error()))
			}
			return m, nil
		}
		m.pins = make(map[project.PortPin]bool, len(v.pins))
		for _, pin := range v.pins {
			m.pins[pin] = true
		}
		m.filter()
	case fileResult:
		m.files.busy = false
		if v.err != nil {
			m.files.err = model.Clean(v.err.Error())
		} else {
			m.files.err = ""
			m.files.items = v.items
			m.files.rebuild()
		}
	case sizeResult:
		m.work.measuring = ""
		if m.work.sizes == nil {
			m.work.sizes = make(map[string]string)
		}
		if v.err != nil {
			m.work.sizes[v.path] = "unavailable"
			m.feedback(model.Clean(v.err.Error()))
		} else {
			m.work.sizes[v.path] = v.size.String()
		}
	case gitInspectionResult:
		if m.work.inspection == v.target {
			v.target.setResult(v, m.now)
		}
	case projectChangeResult:
		m.work.busy = false
		if v.err != nil {
			m.feedback(model.Clean(v.err.Error()))
			return m, nil
		}
		return m, m.readWorkspace()
	case workspaceResult:
		m.work.busy = false
		if v.err != nil {
			m.work.err = model.Clean(v.err.Error())
			return m, nil
		}
		if m.sim != nil {
			m.work.applyDemoPreferences(v.workspace.Projects)
		} else {
			m.work.hidden = v.workspace.Hidden
			m.work.hiddenFolders = v.workspace.HiddenFolders
		}
		m.work.replace(v.workspace.Projects)
		m.work.err = ""
		m.work.updated = m.now
	case actionResult:
		m.feedback(string(v))
	case done:
		// Keep the immediate indicator until the next scan picks up the
		// service's verification window. Failures need no further wait.
		if v.message != "" {
			m.sendingStop = ""
		}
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
		if animation := m.startSweep(); animation != nil {
			return m, tea.Batch(cmd, animation)
		}
		return m, cmd
	}
	return m, nil
}

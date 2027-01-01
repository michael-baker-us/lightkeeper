package service

import (
	"context"
	"encoding/json"
	"errors"
	"lightkeeper/internal/demo"
	"lightkeeper/internal/model"
	"os"
	"slices"
	"testing"
	"time"
)

type fake struct {
	snap    model.Snapshot
	now     time.Time
	signals []string
	fail    bool
	records Records
}

func (f *fake) Save(r Records) error {
	if f.fail {
		return errors.New("full")
	}
	f.records = r
	return nil
}
func (f *fake) start() *Engine {
	e := New(f, f.records)
	e.Scan = func(context.Context) (model.Snapshot, error) { return f.snap, nil }
	e.Now = func() time.Time { return f.now }
	e.Signal = func(t model.Target) error { f.signals = append(f.signals, t.ID); return nil }
	return e
}
func setup(t *testing.T) (*fake, *Engine) {
	t.Helper()
	s := demo.Snapshot()
	s.Source = "live"
	f := &fake{snap: s, now: s.At, records: Records{}}
	for i := range s.Targets {
		x := &s.Targets[i]
		x.Fingerprint = "identity-" + x.ID
		if x.Schedule.Deadline != nil {
			f.records[x.ID] = Record{Fingerprint: x.Fingerprint, Generation: 3, Schedule: x.Schedule, Endpoints: slices.Clone(x.Endpoints)}
		}
	}
	e := f.start()
	e.Snapshot = s
	e.serial = 3
	return f, e
}
func TestCases(t *testing.T) {
	var cases []struct {
		Case    string
		Request model.Request
		Result  struct {
			Revision int64
			Mode     string
			Deadline *time.Time
		}
		Error          string
		Signals        int
		SignalTargets  []string
		AddEndpointTo  string
		Endpoint       model.Endpoint
		Replace, NewID string
		AdvanceUntil   time.Time
	}
	b, _ := os.ReadFile("testdata/cases.json")
	if err := json.Unmarshal(b, &cases); err != nil || len(cases) != 10 {
		t.Fatal(err)
	}
	for _, c := range cases {
		t.Run(c.Case, func(t *testing.T) {
			ctx := context.Background()
			f, e := setup(t)
			var fault *model.Fault
			switch {
			case c.AddEndpointTo != "":
				x := &f.snap.Targets[5]
				x.Endpoints = append(x.Endpoints, c.Endpoint)
				_, fault = f.snap.Resolve(5173, "")
			case !c.AdvanceUntil.IsZero():
				if c.Replace != "" {
					x := &f.snap.Targets[1]
					x.ID = c.NewID
					x.Started = model.Ptr(f.now)
					x.Fingerprint = "new"
				}
				f.now = c.AdvanceUntil
				fault = e.Reconcile(ctx)
				if c.Replace != "" && e.Snapshot.Targets[1].Schedule.Mode != "none" {
					t.Fatal("inherited")
				}
			default:
				var got model.Result
				got, fault = e.Apply(ctx, c.Request)
				if fault == nil && (got.Revision != c.Result.Revision || got.Mode != c.Result.Mode || got.Deadline == nil && c.Result.Deadline != nil || got.Deadline != nil && !got.Deadline.Equal(*c.Result.Deadline)) {
					t.Fatal(got)
				}
			}
			if fault != nil && fault.Code != c.Error || fault == nil && c.Error != "" || len(f.signals) != c.Signals || !slices.Equal(f.signals, c.SignalTargets) {
				t.Fatal(fault, f.signals)
			}
		})
	}
}
func request(e *Engine, op string, sec int) model.Request {
	x := e.Snapshot.Targets[1]
	return model.Request{Op: op, Seconds: sec, Target: x.ID, Revision: x.Revision}
}
func TestStopNoticeExpiresAfterRename(t *testing.T) {
	ctx := context.Background()
	f, e := setup(t)
	f.snap.Targets[1].Owner = "pocket-lab"
	e.Alive = func(model.Target) bool { return false }
	if _, fault := e.Apply(ctx, request(e, "stop", 0)); fault != nil {
		t.Fatal(fault)
	}
	sent := e.Snapshot
	want := f.snap.Targets[1].StopProgress(f.now)
	if len(sent.Stopping) != 1 || sent.Stopping[0] != want || !want.CheckAt.Equal(f.now.Add(5*time.Second)) {
		t.Fatalf("missing or wrong progress: %+v", sent.Stopping)
	}
	// A new listener on the same port must not keep the old outcome visible.
	replacement := &f.snap.Targets[1]
	replacement.ID, replacement.Owner = "replacement", "pixel-lab"
	replacement.Fingerprint = "new-identity"
	f.now = f.now.Add(2 * time.Second)
	check := func(want string) {
		t.Helper()
		if fault := e.Reconcile(ctx); fault != nil {
			t.Fatal(fault)
		}
		if got := e.Snapshot.Notice; got != want {
			t.Fatalf("notice = %q, want %q", got, want)
		}
	}
	const outcome = "pocket-lab exited · listener closed"
	check(outcome)
	if len(e.Snapshot.Stopping) != 0 || len(sent.Stopping) != 1 || sent.Stopping[0] != want {
		t.Fatal("progress did not clear cleanly")
	}
	if delay := e.Delay(20 * time.Second); delay != 6*time.Second {
		t.Fatalf("next refresh in %v, want notice expiry in 6s", delay)
	}
	f.now = f.now.Add(4 * time.Second)
	check(outcome)
	f.now = f.now.Add(2 * time.Second)
	check("")
	if len(f.signals) != 1 || e.Snapshot.Targets[1].Owner != "pixel-lab" {
		t.Fatal(f.signals, e.Snapshot.Targets[1].Owner)
	}
}

func TestStopHidesProgressAsSoonAsListenerCloses(t *testing.T) {
	for _, exits := range []bool{true, false} {
		ctx := context.Background()
		f, e := setup(t)
		alive := true
		e.Alive = func(model.Target) bool { return alive }
		q := request(e, "stop", 0)
		if _, fault := e.Apply(ctx, q); fault != nil {
			t.Fatal(fault)
		}
		f.snap.Targets = slices.Delete(f.snap.Targets, 1, 2)
		f.now = f.now.Add(2 * time.Second)
		if fault := e.Reconcile(ctx); fault != nil || len(e.Snapshot.Stopping) != 0 ||
			e.Snapshot.Notice != "Snowshift · listener closed" || e.Delay(time.Minute) != 3*time.Second {
			t.Fatalf("closure: %v, %+v, %q", fault, e.Snapshot.Stopping, e.Snapshot.Notice)
		}
		alive = !exits
		f.now = f.now.Add(3 * time.Second)
		want := "Snowshift still running · listener closed"
		if exits {
			want = "Snowshift exited · listener closed"
		}
		if fault := e.Reconcile(ctx); fault != nil || e.Snapshot.Notice != want ||
			len(e.pending) != 0 || len(f.signals) != 1 {
			t.Fatalf("final check: %v, %q, %v", fault, e.Snapshot.Notice, f.signals)
		}
	}
}

func TestNoticeExpiryDoesNotClearNewerWarning(t *testing.T) {
	ctx := context.Background()
	f, e := setup(t)
	if _, fault := e.Apply(ctx, request(e, "stop", 0)); fault != nil {
		t.Fatal(fault)
	}
	f.now = f.now.Add(5 * time.Second)
	e.Reconcile(ctx)
	f.snap.Partial = true
	if fault := e.Refresh(ctx); fault == nil {
		t.Fatal("expected scan failure")
	}
	f.now = f.now.Add(time.Minute)
	e.Refresh(ctx)
	if e.Snapshot.Notice != "Scan incomplete · actions paused" {
		t.Fatal(e.Snapshot.Notice)
	}
	f.snap.Partial = false
	e.Refresh(ctx)
	if e.Snapshot.Notice != "" {
		t.Fatal(e.Snapshot.Notice)
	}
}

func TestRestart(t *testing.T) {
	ctx := context.Background()
	f, e := setup(t)
	f.records = Records{}
	e.active = f.records
	if _, err := e.Apply(ctx, request(e, "lease", 1800)); err != nil {
		t.Fatal(err)
	}
	f.now = f.now.Add(20 * time.Minute)
	if _, err := e.Apply(ctx, request(e, "lease", 2700)); err != nil {
		t.Fatal(err)
	}
	e = f.start()
	f.now = f.now.Add(10 * time.Minute)
	e.Reconcile(ctx)
	if len(f.signals) > 0 {
		t.Fatal()
	}
	f.now = f.now.Add(35 * time.Minute)
	e.Reconcile(ctx)
	e.Reconcile(ctx)
	if len(f.signals) != 1 {
		t.Fatal(f.signals)
	}
	f.now = f.now.Add(time.Minute)
	e.Reconcile(ctx)
	if e.Snapshot.Notice != "Snowshift still running and listening after 5s" {
		t.Fatal(e.notice)
	}
}
func TestRefuse(t *testing.T) {
	ctx := context.Background()
	for _, change := range []string{"boot", "uid", "birth", "executable", "protected", "address", "port", "disk", "partial", "release", "crash"} {
		t.Run(change, func(t *testing.T) {
			f, e := setup(t)
			x := &f.snap.Targets[1]
			f.now = f.now.Add(18*time.Minute - time.Nanosecond)
			switch change {
			case "protected":
				x.Protected = model.Ptr("database")
			case "address":
				x.Endpoints[0].Address = "0.0.0.0"
			case "port":
				x.Endpoints[0].Port++
			case "disk":
				f.fail = true
			case "partial":
				f.snap.Partial = true
			case "release":
				if _, fault := e.Apply(ctx, request(e, "release", 0)); fault != nil {
					t.Fatal(fault)
				}
			case "crash":
				r := f.records[x.ID]
				r.Firing = true
				f.records[x.ID] = r
			default:
				x.Fingerprint = change
			}
			f.now = f.now.Add(time.Minute)
			e.Reconcile(ctx)
			if len(f.signals) > 0 {
				t.Fatal(f.signals)
			}
		})
	}
}
func TestDisk(t *testing.T) {
	f, _ := setup(t)
	d := Disk(t.TempDir())
	if err := d.Save(f.records); err != nil {
		t.Fatal(err)
	}
	if r, err := d.Load(); err != nil || len(r) != 3 {
		t.Fatal(r, err)
	}
	os.WriteFile(d.path(), []byte("{}"), 0600)
	if _, err := d.Load(); err == nil {
		t.Fatal()
	}
}
func TestFailedStopNeverShowsProgress(t *testing.T) {
	_, e := setup(t)
	e.Signal = func(model.Target) error { return errors.New("denied") }
	_, fault := e.Apply(context.Background(), request(e, "stop", 0))
	if fault == nil || fault.Code != "stop_failed" || len(e.Snapshot.Stopping) != 0 {
		t.Fatal(fault, e.Snapshot.Stopping)
	}
}

func TestRevalidationAtSignal(t *testing.T) {
	f, e := setup(t)
	reads := 0
	e.Scan = func(context.Context) (model.Snapshot, error) {
		reads++
		if reads == 2 {
			f.snap.Targets[1].Endpoints[0].Address = "127.0.0.2"
		}
		return f.snap, nil
	}
	_, fault := e.Apply(context.Background(), request(e, "stop", 0))
	if fault == nil || fault.Code != "stale_target" || len(f.signals) != 0 {
		t.Fatal(fault, f.signals)
	}
}
func TestNewBootAndOtherOwners(t *testing.T) {
	f, e := setup(t)
	f.snap.Targets[1].ID = "new-boot"
	f.now = f.now.Add(19 * time.Minute)
	e.Reconcile(context.Background())
	if len(f.signals) != 0 || len(e.active) != 2 {
		t.Fatal("new owner inherited a schedule")
	}
	for _, reason := range []string{"system", "database", "foreign", "identity_unknown", "shared"} {
		f.snap.Targets[1].Protected = &reason
		e.Refresh(context.Background())
		if _, fault := e.Apply(context.Background(), request(e, "stop", 0)); fault == nil || fault.Code != "protected" {
			t.Fatal(reason)
		}
	}
}

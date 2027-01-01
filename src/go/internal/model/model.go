// Package model defines the local wire types and display-independent rules.
package model

import (
	"fmt"
	"net"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
)

type Endpoint struct {
	Transport string `json:"transport"`
	Address   string `json:"address"`
	Port      int    `json:"port"`
}

func (e Endpoint) String() string { return net.JoinHostPort(e.Address, strconv.Itoa(e.Port)) }

type Schedule struct {
	Mode     string     `json:"mode"`
	Deadline *time.Time `json:"deadline"`
}
type Target struct {
	ID            string     `json:"id"`
	Revision      int64      `json:"revision"`
	Owner         string     `json:"owner"`
	ApplicationID string     `json:"applicationID,omitempty"`
	PID           int        `json:"pid"`
	Executable    string     `json:"executable"`
	Started       *time.Time `json:"startedAt"`
	RSS           *uint64    `json:"rssBytes"`
	Root          *string    `json:"projectRoot"`
	Branch        *string    `json:"branch"`
	Endpoints     []Endpoint `json:"endpoints"`
	Protected     *string    `json:"protectedReason"`
	Schedule      Schedule   `json:"schedule"`
	Command       string     `json:"command,omitempty"`
	CWD           *string    `json:"cwd,omitempty"`
	Web           bool       `json:"web,omitempty"`
	// Fingerprint is never exported across the socket.
	Fingerprint string `json:"-"`
}

// StopProgress is published only while the target is listening. CheckAt is
// the final verification deadline. A scan can confirm closure sooner.
type StopProgress struct {
	Target    string    `json:"target"`
	Owner     string    `json:"owner"`
	Scope     string    `json:"scope"`
	StartedAt time.Time `json:"startedAt"`
	CheckAt   time.Time `json:"checkAt"`
}

func (t Target) StopProgress(now time.Time) StopProgress {
	return StopProgress{Target: t.ID, Owner: t.Owner, Scope: t.Scope(), StartedAt: now, CheckAt: now.Add(5 * time.Second)}
}

type Snapshot struct {
	Schema   int            `json:"schema"`
	Source   string         `json:"source"`
	Sequence uint64         `json:"sequence"`
	At       time.Time      `json:"capturedAt"`
	Zone     string         `json:"zone"`
	Partial  bool           `json:"partial"`
	Targets  []Target       `json:"targets"`
	Notice   string         `json:"notice,omitempty"`
	Stopping []StopProgress `json:"stopping,omitempty"`
}
type Request struct {
	Visible  *bool      `json:"visible,omitempty"`
	V        int        `json:"v"`
	ID       string     `json:"id"`
	Op       string     `json:"op"`
	Target   string     `json:"target,omitempty"`
	Revision int64      `json:"ifRevision,omitempty"`
	Seconds  int        `json:"durationSeconds,omitempty"`
	Deadline *time.Time `json:"deadline,omitempty"`
	Zone     string     `json:"zone,omitempty"`
}
type Result struct {
	Revision int64 `json:"revision"`
	Schedule
	Status string `json:"status,omitempty"`
}
type Fault struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (f *Fault) Error() string    { return f.Message }
func Err(code, msg string) *Fault { return &Fault{code, msg} }
func Ptr[T any](v T) *T           { return &v }
func Optional(s string) *string {
	if s == "" {
		return nil
	}
	return Ptr(Clean(s))
}
func Value(s *string) string {
	if s == nil {
		return "—"
	}
	return *s
}

var escapes = regexp.MustCompile("\\x1b(?:\\][^\\x07\\x1b]*(?:\\x07|\\x1b\\\\)?|\\[[0-?]*[ -/]*[@-~]|.)")

func Clean(s string) string {
	return strings.Map(func(r rune) rune {
		if !unicode.IsPrint(r) {
			return -1
		}
		return r
	}, escapes.ReplaceAllString(s, ""))
}
func Zone() string {
	z, _ := os.Readlink("/etc/localtime")
	if _, name, ok := strings.Cut(z, "zoneinfo/"); ok {
		return name
	}
	return "UTC"
}
func (s Snapshot) Location() *time.Location {
	z, e := time.LoadLocation(s.Zone)
	if e != nil {
		return time.Local
	}
	return z
}
func (t Target) Ports() []int {
	var p []int
	for _, e := range t.Endpoints {
		p = append(p, e.Port)
	}
	slices.Sort(p)
	return slices.Compact(p)
}
func (t Target) Scope() string {
	var a []string
	for _, p := range t.Ports() {
		a = append(a, fmt.Sprintf(":%d", p))
	}
	return strings.Join(a, " ")
}
func (t Target) Addresses() string {
	var a []string
	for _, e := range t.Endpoints {
		a = append(a, e.String())
	}
	return strings.Join(a, ", ")
}
func (t Target) Path() string {
	if t.Root != nil {
		return *t.Root
	}
	return Value(t.CWD)
}
func (t Target) Exec() string {
	if t.Command != "" {
		return t.Command
	}
	return t.Executable
}
func (t Target) Memory() string {
	if t.RSS == nil {
		return "—"
	}
	return fmt.Sprintf("%d MiB", *t.RSS>>20)
}
func (t Target) Uptime(now time.Time) string {
	if t.Started == nil {
		return "—"
	}
	return max(0, now.Sub(*t.Started)).Truncate(time.Second).String()
}

// ShortUptime fits seven cells. Listeners in the same process share a start time.
func (t Target) ShortUptime(now time.Time) string {
	if t.Started == nil {
		return "—"
	}
	seconds := max(0, int(now.Sub(*t.Started)/time.Second))
	minutes := seconds / 60
	hours := minutes / 60
	days := hours / 24
	switch {
	case days > 0:
		if days >= 100 || hours%24 == 0 {
			return fmt.Sprintf("%dd", days)
		}
		return fmt.Sprintf("%dd %dh", days, hours%24)
	case hours > 0:
		if minutes%60 == 0 {
			return fmt.Sprintf("%dh", hours)
		}
		return fmt.Sprintf("%dh %dm", hours, minutes%60)
	case minutes > 0:
		return fmt.Sprintf("%dm", minutes)
	default:
		return fmt.Sprintf("%ds", seconds)
	}
}

// WithoutProtected leaves the source intact so a view can restore hidden rows.
func (s Snapshot) WithoutProtected() Snapshot {
	visible := make([]Target, 0, len(s.Targets))
	for _, t := range s.Targets {
		if t.Protected == nil {
			visible = append(visible, t)
		}
	}
	s.Targets = visible
	return s
}

func (s Snapshot) Stats() (int, int, uint64) {
	ports := map[int]bool{}
	timed := 0
	var sum uint64
	for _, t := range s.Targets {
		for _, e := range t.Endpoints {
			ports[e.Port] = true
		}
		if t.Schedule.Deadline != nil {
			timed++
		}
		if t.RSS != nil {
			sum += *t.RSS
		}
	}
	return len(ports), timed, sum
}
func (s Snapshot) Find(id string) (Target, bool) {
	for _, t := range s.Targets {
		if t.ID == id {
			return t, true
		}
	}
	return Target{}, false
}
func (s Snapshot) Resolve(p int, id string) (Target, *Fault) {
	var list []Target
	var names []string
	for _, t := range s.Targets {
		if slices.Contains(t.Ports(), p) && (id == "" || id == t.ID) {
			list = append(list, t)
			names = append(names, t.Owner+" ("+t.ID+")")
		}
	}
	if len(list) == 0 {
		return Target{}, Err("not_found", "No matching listener")
	}
	if len(list) > 1 {
		return Target{}, Err("ambiguous", "Choose --target from "+strings.Join(names, ", "))
	}
	return list[0], nil
}

package project

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"lightkeeper/internal/model"
)

type Commit struct {
	Hash      string `json:"hash"`
	Subject   string `json:"subject"`
	Author    string `json:"author"`
	Timestamp int64  `json:"timestamp"`
}

type Change struct {
	Path       string `json:"path"`
	Code       string `json:"code"`
	SizeBytes  *int64 `json:"sizeBytes,omitempty"`
	ModifiedAt *int64 `json:"modifiedAt,omitempty"`
	Openable   bool   `json:"openable"`
	Lines      *Lines `json:"lines,omitempty"`
}
type Lines struct {
	Added   int `json:"added"`
	Removed int `json:"removed"`
}
type Details struct {
	Branch  string   `json:"branch"`
	Status  Status   `json:"status"`
	Files   []Change `json:"files"`
	Commits []Commit `json:"commits"`
	Total   *Lines   `json:"total,omitempty"`
	Warning string   `json:"warning,omitempty"`
}

func commits(ctx context.Context, root string, n int) ([]Commit, error) {
	b, err := git(ctx, root, "log", "--no-show-signature", "--no-patch", "-z", "--format=%h%x00%ct%x00%an%x00%s", "-n", strconv.Itoa(n), "HEAD", "--")
	if err != nil {
		return nil, err
	}
	var result []Commit
	for len(b) > 0 {
		var parts [4]string
		for i := range parts {
			part, rest, ok := bytes.Cut(b, []byte{0})
			if !ok {
				return nil, errors.New("incomplete commit")
			}
			parts[i] = model.Clean(string(part))
			b = rest
		}
		timestamp, err := strconv.ParseInt(parts[1], 10, 64)
		if err != nil {
			return nil, err
		}
		result = append(result, Commit{parts[0], parts[3], parts[2], timestamp})
	}
	return result, nil
}

// The last field can contain spaces and tabs. Renames have a second NUL-terminated
// path, consumed by readStatus. We open the destination only.
func parseChange(record []byte) (Change, bool) {
	fields := map[byte]int{'1': 9, '2': 10, 'u': 11, '?': 2}[record[0]]
	if fields == 0 {
		return Change{}, false
	}
	parts := bytes.SplitN(record, []byte(" "), fields)
	if len(parts) != fields {
		return Change{}, false
	}
	path := string(parts[fields-1])
	if !filepath.IsLocal(path) || filepath.Clean(path) != path || path == "." {
		return Change{}, false
	}
	code := "?"
	if record[0] != '?' {
		if len(parts[1]) != 2 {
			return Change{}, false
		}
		code = strings.Trim(string(parts[1]), ".")
		if record[0] == 'u' {
			code = "!"
		}
	}
	clean := model.Clean(path)
	open := clean == path && utf8.ValidString(path) && !strings.HasSuffix(code, "D")
	return Change{Path: clean, Code: code, Openable: open}, true
}

// Numstat uses a blank pathname followed by two paths for a rename.
// Binary files have '-' counts and do not contribute to line totals.
func addStats(data []byte, stats map[string]Lines) error {
	bad := errors.New("invalid line counts")
	for len(data) > 0 {
		line, rest, ok := bytes.Cut(data, []byte{0})
		if !ok {
			return bad
		}
		data = rest
		parts := bytes.SplitN(line, []byte{'\t'}, 3)
		if len(parts) != 3 {
			return bad
		}
		path := parts[2]
		if len(path) == 0 {
			_, data, ok = bytes.Cut(data, []byte{0})
			if !ok {
				return bad
			}
			path, data, ok = bytes.Cut(data, []byte{0})
			if !ok {
				return bad
			}
		}
		if string(parts[0]) == "-" && string(parts[1]) == "-" {
			continue
		}
		a, e := strconv.Atoi(string(parts[0]))
		d, f := strconv.Atoi(string(parts[1]))
		if e != nil || f != nil || a < 0 || d < 0 {
			return bad
		}
		old := stats[string(path)]
		stats[string(path)] = Lines{old.Added + a, old.Removed + d}
	}
	return nil
}

func ReadDetails(parent context.Context, root string) (Details, error) {
	var d Details
	if dir, _ := Resolve(root); dir == "" || dir != root {
		return d, errors.New("select a Git worktree root")
	}
	ctx, cancel := context.WithTimeout(parent, 4*time.Second)
	defer cancel()
	d.Files = []Change{}
	d.Commits = []Commit{}
	d.Status, d.Branch = readTree(ctx, root, &d.Files)
	if d.Status.Error != "" {
		return Details{}, errors.New(d.Status.Error)
	}
	recent, err := commits(ctx, root, 6)
	if err == nil && len(recent) > 0 {
		d.Commits = recent
		d.Status.Latest = &recent[0]
	} else if _, err := git(ctx, root, "rev-parse", "--verify", "HEAD"); err == nil || ctx.Err() != nil {
		d.Warning = "Commit history unavailable"
		return d, nil
	}
	if d.Status.Changed == d.Status.Untracked {
		return d, nil
	}
	args := []string{"diff", "--numstat", "-z", "--no-ext-diff", "--no-textconv", "--ignore-submodules=all"}
	// Without an initial commit, use the staged diff against the empty tree.
	base := "HEAD"
	if d.Status.Latest == nil {
		base = "--cached"
	}
	b, err := git(ctx, root, append(args, base, "--")...)
	stats := make(map[string]Lines)
	if err != nil || addStats(b, stats) != nil {
		d.Warning = "Line counts unavailable"
		return d, nil
	}
	d.Total = &Lines{}
	for i, file := range d.Files {
		if n, ok := stats[file.Path]; ok && file.Code != "?" && file.Code != "!" {
			d.Files[i].Lines = &n
			d.Total.Added += n.Added
			d.Total.Removed += n.Removed
		}
	}
	if base == "--cached" {
		d.Warning = "Line counts cover staged files until the first commit."
	}
	return d, nil
}

func (c Commit) Age(now time.Time) string {
	return Age(c.Timestamp, now)
}

// Age is shared by commit times and file modification times.
func Age(timestamp int64, now time.Time) string {
	at := time.Unix(timestamp, 0).In(now.Location())
	if at.After(now) {
		return at.Format("Jan 2")
	}
	age := now.Sub(at)
	switch {
	case age < time.Minute:
		return "now"
	case age < time.Hour:
		return fmt.Sprintf("%dm ago", int(age.Minutes()))
	case age < 24*time.Hour:
		return fmt.Sprintf("%dh ago", int(age.Hours()))
	default:
		return fmt.Sprintf("%dd ago", int(age.Hours()/24))
	}
}

func (c Change) Label() string {
	s := fmt.Sprintf("%-2s  %s", c.Code, c.Path)
	if c.Lines != nil {
		s += fmt.Sprintf("   +%d −%d", c.Lines.Added, c.Lines.Removed)
	}
	return s
}
func (s Status) Sync() string {
	if s.Upstream == "" {
		return "No upstream"
	}
	if s.MissingUpstream {
		return s.Upstream + " · tracking ref unavailable"
	}
	return fmt.Sprintf("↑%d ↓%d %s", s.Ahead, s.Behind, s.Upstream)
}

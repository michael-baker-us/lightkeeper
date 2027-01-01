package project

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"lightkeeper/internal/model"
)

type Status struct {
	Pending         bool    `json:"pending,omitempty"`
	MissingUpstream bool    `json:"missingUpstream,omitempty"`
	LastEdit        *int64  `json:"lastEdit,omitempty"`
	Latest          *Commit `json:"latest,omitempty"`
	Remote          *Remote `json:"remote,omitempty"`
	Upstream        string  `json:"upstream"`
	Ahead           int     `json:"ahead"`
	Behind          int     `json:"behind"`
	Changed         int     `json:"changed"`
	Staged          int     `json:"staged"`
	Modified        int     `json:"modified"`
	Untracked       int     `json:"untracked"`
	Conflicts       int     `json:"conflicts"`
	Error           string  `json:"error,omitempty"`
}

func (s Status) Summary() string {
	switch {
	case s.Pending:
		return "Not checked"
	case s.Error != "":
		return s.Error
	case s.Conflicts > 0:
		return fmt.Sprintf("%d conflicted", s.Conflicts)
	case s.Changed == 0:
		return "Clean"
	case s.Changed == 1:
		return "1 change"
	default:
		return fmt.Sprintf("%d changes", s.Changed)
	}
}

func parseStatus(data []byte) (Status, string) {
	return readStatus(data, nil, 0)
}

func readStatus(data []byte, files *[]Change, limit int) (Status, string) {
	var s Status
	var branch, commit string
	for len(data) != 0 {
		record, rest, ok := bytes.Cut(data, []byte{0})
		if !ok || len(record) < 2 {
			return Status{Error: "Incomplete status"}, ""
		}
		data = rest
		if files != nil && record[0] != '#' && (limit == 0 || len(*files) < limit) {
			file, ok := parseChange(record)
			if !ok {
				return Status{Error: "Incomplete status"}, ""
			}
			*files = append(*files, file)
		}
		switch record[0] {
		case '#':
			key, value, _ := strings.Cut(string(record[2:]), " ")
			switch key {
			case "branch.head":
				branch = model.Clean(value)
			case "branch.oid":
				commit = value
			case "branch.upstream":
				s.Upstream = model.Clean(value)
				s.MissingUpstream = true
			case "branch.ab":
				n, _ := fmt.Sscanf(value, "+%d -%d", &s.Ahead, &s.Behind)
				s.MissingUpstream = n != 2
			}
		case '1', '2':
			if len(record) < 5 {
				return Status{Error: "Incomplete status"}, ""
			}
			s.Changed++
			if record[2] != '.' {
				s.Staged++
			}
			if record[3] != '.' {
				s.Modified++
			}
			if record[0] == '2' {
				_, data, ok = bytes.Cut(data, []byte{0})
				if !ok {
					return Status{Error: "Incomplete rename"}, ""
				}
			}
		case 'u':
			s.Changed++
			s.Conflicts++
		case '?':
			s.Changed++
			s.Untracked++
		}
	}
	if branch == "(detached)" && len(commit) >= 8 {
		branch = "detached " + model.Clean(commit[:8])
	}
	if branch == "" {
		return Status{Error: "Status unavailable"}, ""
	}
	return s, branch
}

// Run only when a workspace is requested. No network, index writes, external
// file monitors, submodule commands or repository-provided filter programs.
func gitCommand(ctx context.Context, dir string, args ...string) *exec.Cmd {
	flags := []string{"--no-optional-locks", "--no-pager", "-c", "log.showSignature=false", "-c", "core.pager=cat", "-c", "core.fsmonitor=false", "-c", "core.hooksPath=/dev/null", "-c", "core.untrackedCache=false"}
	cmd := exec.CommandContext(ctx, "/usr/bin/git", append(flags, args...)...)
	cmd.Dir = dir
	cmd.Env = []string{"LC_ALL=C", "PATH=/usr/bin:/bin", "GIT_CONFIG_NOSYSTEM=1", "GIT_TERMINAL_PROMPT=0", "GIT_ALLOW_PROTOCOL=", "GIT_NO_LAZY_FETCH=1"}
	return cmd
}

func git(ctx context.Context, dir string, args ...string) ([]byte, error) {
	cmd := gitCommand(ctx, dir, args...)
	cmd.Env = append(cmd.Env, "GIT_CONFIG_GLOBAL=/dev/null")
	return gitOutput(cmd)
}

// Only the config query sees the user's settings. Let Git resolve tilde paths,
// conditional includes and worktree overrides before isolating status again.
func excludesFile(ctx context.Context, root string) (string, error) {
	cmd := gitCommand(ctx, root, "config", "--includes", "--path", "-z", "--get", "core.excludesFile")
	for _, key := range []string{"HOME", "XDG_CONFIG_HOME", "GIT_CONFIG_GLOBAL"} {
		if value, ok := os.LookupEnv(key); ok {
			cmd.Env = append(cmd.Env, key+"="+value)
		}
	}
	b, err := gitOutput(cmd)
	if err == nil {
		return strings.TrimSuffix(string(b), "\x00"), nil
	}
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 1 {
		return "", err
	}
	// Git uses this default when core.excludesFile is unset.
	base := os.Getenv("XDG_CONFIG_HOME")
	if base == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		base = filepath.Join(home, ".config")
	}
	return filepath.Join(base, "git", "ignore"), nil
}

func gitOutput(cmd *exec.Cmd) ([]byte, error) {
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err = cmd.Start(); err != nil {
		return nil, err
	}
	const limit = 1 << 20
	b, err := io.ReadAll(io.LimitReader(stdout, limit+1))
	if len(b) > limit || err != nil {
		_ = cmd.Process.Kill()
		err = fmt.Errorf("status exceeded %d bytes", limit)
	}
	if wait := cmd.Wait(); wait != nil {
		return nil, wait
	}
	return b, err
}

func inspectGit(parent context.Context, root string) (Status, string) {
	ctx, cancel := context.WithTimeout(parent, 1500*time.Millisecond)
	defer cancel()
	status, branch := readTree(ctx, root, nil)
	if status.Error == "" {
		if recent, err := commits(ctx, root, 1); err == nil && len(recent) > 0 {
			status.Latest = &recent[0]
		}
	}
	return status, branch
}

func readTree(ctx context.Context, root string, files *[]Change) (Status, string) {
	cfg, err := config(ctx, root)
	if err == nil {
		if cfg.unsafe {
			return Status{Error: "Custom Git config"}, ""
		}
		ignore, err := excludesFile(ctx, root)
		if err != nil {
			return Status{Error: "Git ignore settings unavailable"}, ""
		}
		// Count the same paths in summaries and details, even in entirely new directories.
		b, err := git(ctx, root, "-c", "core.excludesFile="+ignore, "status",
			"--porcelain=v2", "--branch", "--ahead-behind", "-z", "--ignore-submodules=all", "--untracked-files=all")
		if err == nil {
			limit := 0
			if files == nil {
				// Summaries need only a bounded set of paths. Details still list every change.
				files = &[]Change{}
				limit = editLimit
			}
			s, branch := readStatus(b, files, limit)
			if s.Error == "" && s.Changed > 0 && s.Changed <= editLimit {
				s.LastEdit = changedFileTimes(ctx, root, *files)
			}
			s.Remote = cfg.remote(branch)
			return s, branch
		}
	}
	if ctx.Err() != nil {
		return Status{Error: "Timed out"}, ""
	}
	return Status{Error: "Git unavailable"}, ""
}

// Never walk a worktree or report a sample of a large change set as its latest edit.
const editLimit = 128

func changedFileTimes(ctx context.Context, dir string, files []Change) *int64 {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil
	}
	defer root.Close()
	var latest *int64
	for i := range files {
		if ctx.Err() != nil {
			return nil
		}
		f := &files[i]
		if !f.Openable {
			continue
		}
		info, err := root.Lstat(f.Path)
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		f.SizeBytes = new(info.Size())
		f.ModifiedAt = new(info.ModTime().Unix())
		if latest == nil || *f.ModifiedAt > *latest {
			latest = f.ModifiedAt
		}
	}
	return latest
}

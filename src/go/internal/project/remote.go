package project

import (
	"context"
	"errors"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"time"

	"lightkeeper/internal/model"
)

// Only the validated, credential-free destination goes to the UI. Never
// serialize the config or include Git's stderr in an error.
type Remote struct {
	Name        string `json:"name"`
	Destination string `json:"destination"`
	Web         string `json:"web,omitempty"`
	CanFetch    bool   `json:"canFetch"`
}
type repositoryConfig struct {
	values                  map[string]string
	unsafe, customTransport bool
}

func config(ctx context.Context, root string) (repositoryConfig, error) {
	c := repositoryConfig{values: make(map[string]string)}
	b, err := git(ctx, root, "config", "--includes", "--list", "-z")
	if err != nil {
		return c, err
	}
	for _, line := range strings.Split(string(b), "\x00") {
		k, v, _ := strings.Cut(line, "\n")
		if (strings.HasPrefix(k, "filter.") && (strings.HasSuffix(k, ".clean") || strings.HasSuffix(k, ".process"))) || k == "core.worktree" {
			c.unsafe = true
		}
		switch {
		case strings.HasPrefix(k, "branch.") && strings.HasSuffix(k, ".remote"), strings.HasPrefix(k, "remote.") && strings.HasSuffix(k, ".url"):
			c.values[k] = v
		case strings.HasPrefix(k, "url."), strings.HasPrefix(k, "credential."), strings.HasPrefix(k, "http."), strings.HasPrefix(k, "protocol."), strings.HasSuffix(k, ".uploadpack"), strings.HasSuffix(k, ".vcs"), k == "core.sshcommand", k == "core.gitproxy":
			c.customTransport = true
		}
	}
	return c, nil
}

var remoteName = regexp.MustCompile(`^[a-zA-Z0-9_][a-zA-Z0-9_.-]*$`)
var hostName = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9.-]*$`)
var webPath = regexp.MustCompile(`^/([a-zA-Z0-9_.-]+/)+[a-zA-Z0-9_.-]+$`)

func (c repositoryConfig) remote(branch string) *Remote {
	name := c.values["branch."+branch+".remote"]
	if name == "" {
		name = "origin"
	}
	if !remoteName.MatchString(name) || strings.Contains(name, "..") {
		return nil
	}
	raw := c.values["remote."+name+".url"]
	if raw == "" || raw != model.Clean(raw) {
		return nil
	}
	r := &Remote{Name: name, CanFetch: !c.customTransport}
	if filepath.IsAbs(raw) {
		r.Destination = raw
		return r
	}
	if strings.HasPrefix(raw, "git@") {
		left, right, ok := strings.Cut(raw, ":")
		if !ok {
			return nil
		}
		raw = "ssh://" + left + "/" + right
	}
	u, err := url.Parse(raw)
	if err != nil || u.RawQuery != "" || u.Fragment != "" || !hostName.MatchString(u.Hostname()) || !webPath.MatchString(u.Path) || filepath.Clean(u.Path) != u.Path || u.RawPath != "" {
		return nil
	}
	if u.Scheme != "https" && u.Scheme != "ssh" {
		return nil
	}
	if u.User != nil && (u.Scheme != "ssh" || u.User.String() != "git") {
		u.User = nil
		r.CanFetch = false
	}
	r.Destination = u.String()
	if (u.Host == "github.com" || u.Host == "gitlab.com") && !strings.Contains(u.Path, "/-/") {
		r.Web = "https://" + u.Host + strings.TrimSuffix(u.Path, ".git")
	}
	return r
}

// Fetch is the only network-capable operation. Revalidate the exact target
// shown to the user and restrict updates to this remote's tracking refs.
func Fetch(parent context.Context, root, name, destination string) error {
	ctx, cancel := context.WithTimeout(parent, 25*time.Second)
	defer cancel()
	dir, branch := Resolve(root)
	if dir == "" || dir != root {
		return errors.New("select a Git worktree root")
	}
	cfg, err := config(ctx, root)
	r := cfg.remote(branch)
	if err != nil || cfg.unsafe || r == nil || !r.CanFetch || r.Name != name || r.Destination != destination {
		return errors.New("remote changed or unavailable — refresh and retry")
	}
	protocol := "https"
	if filepath.IsAbs(destination) {
		protocol = "file"
	} else if strings.HasPrefix(destination, "ssh://") {
		protocol = "ssh"
	}
	cmd := exec.CommandContext(ctx, "/usr/bin/git", "-c", "core.hooksPath=/dev/null", "-c", "core.fsmonitor=false", "-c", "credential.helper=", "-c", "http.followRedirects=false", "-c", "fetch.writeCommitGraph=false", "fetch", "--quiet", "--no-auto-maintenance", "--no-write-fetch-head", "--no-recurse-submodules", "--no-tags", "--no-prune", "--", destination, "+refs/heads/*:refs/remotes/"+name+"/*")
	cmd.Dir = root
	cmd.Env = []string{"PATH=/usr/bin:/bin", "LC_ALL=C", "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null", "GIT_TERMINAL_PROMPT=0", "GIT_ALLOW_PROTOCOL=" + protocol, "GIT_NO_LAZY_FETCH=1", "GIT_SSH_COMMAND=/usr/bin/ssh -o BatchMode=yes -o StrictHostKeyChecking=yes", "SSH_AUTH_SOCK=" + os.Getenv("SSH_AUTH_SOCK")}
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return errors.New("fetch timed out")
		}
		return errors.New("fetch failed — check connectivity or run git fetch in Terminal for authentication")
	}
	return nil
}

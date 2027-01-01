package project

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestDetailsAndFetch(t *testing.T) {
	setGitTestHome(t, t.TempDir())
	root := t.TempDir()
	upstream := t.TempDir()
	run := func(dir string, args ...string) string {
		t.Helper()
		cmd := exec.Command("/usr/bin/git", args...)
		cmd.Dir = dir
		cmd.Env = []string{"PATH=/usr/bin:/bin", "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null", "HOME=" + root}
		b, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatal(args, err, string(b))
		}
		return strings.TrimSpace(string(b))
	}
	for _, dir := range []string{root, upstream} {
		run(dir, "init", "-b", "main")
		run(dir, "config", "user.name", "Test User")
		run(dir, "config", "user.email", "example@example.invalid")
	}
	write := func(name, content string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(root, name), []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	ctx := context.Background()
	details := func() Details {
		t.Helper()
		d, err := ReadDetails(ctx, root)
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	write("a file", "one\ntwo\n")
	write("old", "stay\n")
	write("binary", "\x00first")
	run(root, "add", ".")
	if d := details(); d.Status.Latest != nil || d.Total == nil || d.Total.Added != 3 {
		t.Fatal(d)
	}
	run(root, "commit", "-m", "Initial local")
	run(root, "mv", "old", "new name")
	write("a file", "one\nthree\n")
	run(root, "add", "a file")
	write("a file", "one\nthree\nfour\n")
	write("untracked", "content")
	write("binary", "\x00second")
	run(upstream, "commit", "--allow-empty", "-m", "Upstream only")
	run(root, "remote", "add", "origin", upstream)
	d := details()
	if d.Status.Latest == nil || d.Status.Latest.Subject != "Initial local" || d.Status.Latest.Author != "Test User" || len(d.Files) != 4 || d.Total == nil || *d.Total != (Lines{2, 1}) {
		t.Fatalf("%+v %#v", d, d.Total)
	}
	summary, _ := inspectGit(ctx, root)
	if d.Status.LastEdit == nil || summary.LastEdit == nil || *d.Status.LastEdit != *summary.LastEdit {
		t.Fatal("missing or inconsistent edit metadata")
	}
	codes := map[string]string{}
	for _, f := range d.Files {
		codes[f.Path] = f.Code
		info, err := os.Stat(filepath.Join(root, f.Path))
		if err != nil || f.SizeBytes == nil || *f.SizeBytes != info.Size() || f.ModifiedAt == nil || *f.ModifiedAt != info.ModTime().Unix() {
			t.Fatal("wrong modification time", f.Path)
		}
		if f.Path == "binary" && f.Lines != nil {
			t.Fatal(f)
		}
	}
	if codes["a file"] != "MM" || codes["new name"] != "R" || codes["untracked"] != "?" {
		t.Fatal(codes)
	}
	before := run(root, "status", "--porcelain")
	if err := Fetch(ctx, root, "origin", upstream+"-changed"); err == nil {
		t.Fatal("fetched changed target")
	}
	if err := Fetch(ctx, root, "origin", upstream); err != nil {
		t.Fatal(err)
	}
	if before != run(root, "status", "--porcelain") || run(root, "log", "-1", "--format=%s", "origin/main") != "Upstream only" || run(root, "branch", "--show-current") != "main" {
		t.Fatal("unexpected fetch result")
	}
	run(root, "config", "core.sshCommand", "false")
	if err := Fetch(ctx, root, "origin", upstream); err == nil {
		t.Fatal("custom transport enabled")
	}
	run(root, "config", "filter.bad.clean", "false")
	if _, err := ReadDetails(ctx, root); err == nil {
		t.Fatal("custom clean filter allowed")
	}
}
func TestMissingTrackingRef(t *testing.T) {
	s, _ := parseStatus([]byte("# branch.head main\x00# branch.upstream origin/main\x00"))
	if !s.MissingUpstream || !strings.Contains(s.Sync(), "unavailable") {
		t.Fatal(s)
	}
}

func TestRemotePresentation(t *testing.T) {
	for raw, want := range map[string]string{"git@github.com:example/repo.git": "https://github.com/example/repo", "https://gitlab.com/example/sub/team.git": "https://gitlab.com/example/sub/team"} {
		c := repositoryConfig{values: map[string]string{"remote.origin.url": raw}}
		if r := c.remote("main"); r == nil || r.Web != want || !r.CanFetch {
			t.Fatal(r)
		}
	}
	for _, raw := range []string{"https://user:secret@github.com/user/repo.git", "ext::bad", "http://example.invalid/a/b", "https://github.com/foo/bar?secret", "ssh://-bad/foo/bar", "https://github.com/foo/../bar"} {
		c := repositoryConfig{values: map[string]string{"remote.origin.url": raw}}
		if r := c.remote("main"); r != nil && (r.CanFetch || strings.Contains(r.Destination, "secret")) {
			t.Fatal(r)
		}
	}
}

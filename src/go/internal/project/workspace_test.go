package project

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"lightkeeper/internal/demo"
	"lightkeeper/internal/model"
)

func TestStatusRecords(t *testing.T) {
	records := "# branch.oid 12345678aaaa\x00# branch.head (detached)\x00# branch.upstream origin/main\x00# branch.ab +12 -3\x00" +
		"1 MM a\x002 R. b\x00? renamed\x00? untracked\nname\x00u UU c\x00"
	got, branch := parseStatus([]byte(records))
	want := Status{Upstream: "origin/main", Ahead: 12, Behind: 3, Changed: 4, Staged: 2, Modified: 1, Untracked: 1, Conflicts: 1}
	if got != want || branch != "detached 12345678" {
		t.Fatalf("%+v %s", got, branch)
	}
	if s, _ := parseStatus([]byte("# branch.head main\x00? partial")); s.Error == "" {
		t.Fatal("partial result reported clean")
	}
}

func TestSummaryCountsUntrackedFilesInsideDirectories(t *testing.T) {
	setGitTestHome(t, t.TempDir())
	root := t.TempDir()
	ctx := context.Background()
	if _, err := git(ctx, root, "init", "-q"); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "new folder", "nested"), 0700); err != nil {
		t.Fatal(err)
	}
	for path, content := range map[string]string{
		".git/info/exclude":             "*.log\n",
		"new folder/first":              "one",
		"new folder/nested/second":      "two",
		"new folder/nested/ignored.log": "ignored",
	} {
		if err := os.WriteFile(filepath.Join(root, path), []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	summary, _ := inspectGit(ctx, root)
	details, err := ReadDetails(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	if summary.Error != "" || summary.Changed != 2 || summary.Untracked != 2 ||
		summary.Changed != len(details.Files) || summary.Untracked != details.Status.Untracked {
		t.Fatalf("summary %+v, files %+v", summary, details.Files)
	}
}

func TestLastEditUsesOnlyChangedRegularFiles(t *testing.T) {
	setGitTestHome(t, t.TempDir())
	root := t.TempDir()
	ctx := context.Background()
	if _, err := git(ctx, root, "init", "-q"); err != nil {
		t.Fatal(err)
	}
	write := func(name string, seconds int64) {
		t.Helper()
		path := filepath.Join(root, name)
		if err := os.WriteFile(path, nil, 0600); err != nil {
			t.Fatal(err)
		}
		at := time.Unix(seconds, 0)
		if err := os.Chtimes(path, at, at); err != nil {
			t.Fatal(err)
		}
	}
	write("a", 200)
	write("b", 100)
	if err := os.Symlink(filepath.Join(root, "a"), filepath.Join(root, "link")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(t.TempDir(), filepath.Join(root, "outside")); err != nil {
		t.Fatal(err)
	}
	d, err := ReadDetails(ctx, root)
	if err != nil || d.Status.LastEdit == nil || *d.Status.LastEdit != 200 || len(d.Files) != 4 {
		t.Fatal(err, d)
	}
	for _, f := range d.Files {
		if (f.Path == "link" || f.Path == "outside") && f.ModifiedAt != nil {
			t.Fatal(f)
		}
	}
	write("b", 300)
	if s, _ := inspectGit(ctx, root); s.LastEdit == nil || *s.LastEdit != 300 {
		t.Fatal("refresh did not pick up a newer edit", s)
	}
	for i := 4; i <= editLimit; i++ {
		write(fmt.Sprintf("extra-%d", i), 400)
	}
	s, _ := inspectGit(ctx, root)
	d, err = ReadDetails(ctx, root)
	if err != nil || s.Changed != editLimit+1 || s.LastEdit != nil || d.Status.LastEdit != nil || len(d.Files) != s.Changed {
		t.Fatal("large changes must retain counts and all paths without reporting a partial edit time", err, s)
	}
}

func TestProjectWorktrees(t *testing.T) {
	base := t.TempDir()
	setGitTestHome(t, base)
	root := filepath.Join(base, "repo 風")
	if err := os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(base, "settings")
	run := func(args ...string) {
		cmd := exec.Command("/usr/bin/git", args...)
		cmd.Dir = root
		cmd.Env = []string{"PATH=/usr/bin:/bin", "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null", "HOME=" + base}
		if b, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s: %v %s", args, err, b)
		}
	}
	run("init", "-b", "main")
	run("-c", "user.email=test@example.invalid", "-c", "user.name=test", "commit", "--allow-empty", "-m", "initial")
	other := filepath.Join(base, "feature")
	run("worktree", "add", "-b", "feature", other)
	if err := os.WriteFile(filepath.Join(other, "untracked"), []byte("x"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{root, other, other} {
		if _, err := Pin(dir, path, true); err != nil {
			t.Fatal(err)
		}
	}
	pins, err := Pins(dir)
	if err != nil || len(pins) != 2 {
		t.Fatal(pins, err)
	}
	s := model.Snapshot{Source: "live", Targets: []model.Target{{Root: &pins[0], Branch: model.Ptr("main"), RSS: model.Ptr(uint64(42)), Endpoints: []model.Endpoint{{Port: 80}, {Port: 81}}}}}
	items := Workspace{}.collectProjects(context.Background(), s, pins, nil, true, false)
	if len(items) != 2 || items[0].Branch != "feature" || items[0].Git.Untracked != 1 || items[0].Processes != 0 || items[1].Git.Summary() != "Clean" || *items[1].RSS != 42 || len(items[1].Ports) != 2 {
		t.Fatalf("%+v %+v %+v", items, items[0].Git, items[1].Git)
	}
	run("config", "filter.sample.clean", "false")
	if status, _ := inspectGit(context.Background(), root); status.Error != "Custom Git config" {
		t.Fatal(status)
	}
	run("worktree", "remove", "--force", other)
	items = Workspace{}.collectProjects(context.Background(), s, pins, nil, true, false)
	if items[0].Git.Error == "" {
		t.Fatal("missing pin shown as clean")
	}
	if _, err := Pin(dir, other, false); err != nil {
		t.Fatal(err)
	}
	if pins, err = Pins(dir); err != nil || len(pins) != 1 {
		t.Fatal(pins, err)
	}
	if _, err := Pin(dir, base, true); err == nil {
		t.Fatal("pinned non-repo")
	}
}

func TestDemoGrouping(t *testing.T) {
	items := Workspace{}.collectProjects(context.Background(), demo.Stack().S, nil, nil, false, false)
	for _, p := range items {
		if p.Name == "snowshift" {
			if len(p.Ports) != 10 || p.Processes != 3 || p.Memory() != "582 MiB" || p.Git.Changed != 3 {
				t.Fatal(p)
			}
			return
		}
	}
	t.Fatal(items)
}

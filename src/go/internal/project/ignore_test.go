package project

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func setGitTestHome(t *testing.T, home string) {
	t.Helper()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(home, ".gitconfig"))
}

func TestGlobalIgnoreInSummaryAndDetails(t *testing.T) {
	home := t.TempDir()
	setGitTestHome(t, home)
	root := filepath.Join(home, "website")
	write := func(path, content string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	cmd := exec.Command("/usr/bin/git", "init", "-q", root)
	cmd.Env = []string{"HOME=" + home, "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null"}
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	check := func(want ...string) {
		t.Helper()
		summary, _ := inspectGit(ctx, root)
		if summary.Error != "" || summary.Changed != len(want) || summary.Untracked != len(want) {
			t.Fatalf("summary: %+v, want %v", summary, want)
		}
		d, err := ReadDetails(ctx, root)
		if err != nil || len(d.Files) != len(want) || d.Status.Untracked != len(want) {
			t.Fatalf("details: %+v, %v, want %v", d, err, want)
		}
		for i, path := range want {
			if d.Files[i].Path != path {
				t.Fatalf("files: %+v, want %v", d.Files, want)
			}
		}
	}

	const settings = ".claude/settings.local.json"
	write(filepath.Join(root, settings), "{}")
	write(filepath.Join(home, ".config/git/ignore"), "**/"+settings+"\n")
	check()
	write(filepath.Join(root, "keep.txt"), "visible")
	check("keep.txt")

	xdg := filepath.Join(home, "other config")
	t.Setenv("XDG_CONFIG_HOME", xdg)
	write(filepath.Join(xdg, "git/ignore"), "keep.txt\n")
	check(settings)

	// The custom ignore path applies, but global filter settings must not
	// reach either the local config safety check or the status command.
	write(filepath.Join(home, ".gitconfig"), "[core]\n  excludesFile = ~/my ignores\n[filter \"unused\"]\n  clean = false\n")
	write(filepath.Join(home, "my ignores"), "**/"+settings+"\n")
	check("keep.txt")
	write(filepath.Join(home, "my ignores"), "**/"+settings+"\nkeep.txt\n")
	check()

	write(filepath.Join(home, "repo rules"), "keep.txt\n")
	if _, err := git(ctx, root, "config", "--local", "core.excludesFile", filepath.Join(home, "repo rules")); err != nil {
		t.Fatal(err)
	}
	check(settings)
}

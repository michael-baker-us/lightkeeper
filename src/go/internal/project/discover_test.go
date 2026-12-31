package project

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"lightkeeper/internal/demo"
	"lightkeeper/internal/model"
)

func TestWorkspaceDiscovery(t *testing.T) {
	home, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	ctx := context.Background()
	write := func(path, text string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	repo := func(path string) string {
		path = filepath.Join(home, path)
		write(filepath.Join(path, ".git", "HEAD"), "ref: refs/heads/main\n")
		return path
	}
	active := repo("repos/web")
	idle := repo("anywhere/group/subteam/server")
	linked := filepath.Join(home, "Projects", "linked")
	write(filepath.Join(home, "admin", "HEAD"), "ref: refs/heads/topic\n")
	write(filepath.Join(linked, ".git"), "gitdir: ../../admin\n")
	for _, path := range []string{"repos/web/nested", "repos/.hidden", "repos/node_modules/module", "Library/Caches/other", "Downloads/demo.app/inside", ".external/hidden", "outside/build/inside", ".Trash/repo", "other/vendor/test"} {
		repo(path)
	}
	if err := os.Symlink(filepath.Join(home, ".external"), filepath.Join(home, "repos", "alias")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(home, ".external"), filepath.Join(home, "Code")); err != nil {
		t.Fatal(err)
	}
	roots, err := discover(ctx, Search{Folders: defaultFolders()})
	if err != nil {
		t.Fatal(err)
	}
	found := branches(ctx, roots)
	if len(found) != 3 || found[active] != "main" || found[idle] != "main" || found[linked] != "topic" {
		t.Fatal(found)
	}
	s := model.Snapshot{Source: "live", Targets: []model.Target{{Root: &active, Branch: model.Ptr("main"), Endpoints: []model.Endpoint{{Port: 5173}}}}}
	dir := filepath.Join(home, ".portside")
	w, err := LoadWorkspace(ctx, s, dir, false, false)
	items := w.Projects
	if err != nil || len(items) != 3 || items[0].Path != active || !items[0].Discovered || items[0].PortList() != ":5173" {
		t.Fatal(items, err)
	}
	for _, item := range items[1:] {
		if !item.Discovered || item.Pinned || item.Git == nil || !item.Git.Pending || item.Git.Summary() == "Clean" || item.PortList() != "Idle" {
			t.Fatal(item)
		}
	}
	if info, err := os.Stat(filepath.Join(dir, indexFile)); err != nil || info.Mode().Perm() != 0600 {
		t.Fatal("missing or unsafe cache", err)
	}
	if _, err := os.Stat(filepath.Join(dir, folders.file)); !os.IsNotExist(err) {
		t.Fatal("discovery changed search preferences")
	}
	if _, err := Pin(dir, idle, true); err != nil {
		t.Fatal(err)
	}
	w, err = LoadWorkspace(ctx, s, dir, false, false)
	items = w.Projects
	if err != nil || len(items) != 3 || items[0].Path != idle || !items[0].Pinned || !items[0].Discovered {
		t.Fatal(items, err)
	}
	if _, err := Pin(dir, idle, false); err != nil {
		t.Fatal(err)
	}
	w, err = LoadWorkspace(ctx, s, dir, true, false)
	items = w.Projects
	if err != nil || len(items) != 3 {
		t.Fatal(items, err)
	}
	for _, item := range items {
		if item.Git.Pending || item.Pinned {
			t.Fatal(item)
		}
	}
	w, err = LoadWorkspace(ctx, demo.New().S, dir, true, false)
	items = w.Projects
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range items {
		if item.Discovered {
			t.Fatal("live repo leaked into demo")
		}
	}
}

func TestSearchFoldersAndVisibility(t *testing.T) {
	home, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	dir := filepath.Join(home, ".portside")
	base := filepath.Join(home, "repos")
	custom, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	web := filepath.Join(base, "web")
	other := filepath.Join(custom, "web")
	for _, root := range []string{web, other} {
		if err := os.MkdirAll(filepath.Join(root, ".git"), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, ".git", "HEAD"), []byte("ref: refs/heads/topic\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := EditFolder(dir, custom, true); err != nil {
		t.Fatal(err)
	}
	if _, err := Pin(dir, web, true); err != nil {
		t.Fatal(err)
	}
	if _, err := Hide(dir, web, true); err != nil {
		t.Fatal(err)
	}
	s := model.Snapshot{Source: "live", Targets: []model.Target{{Root: &web, Branch: model.Ptr("topic"), Endpoints: []model.Endpoint{{Port: 5173}}}}}
	load := func(s model.Snapshot, reveal bool) Workspace {
		t.Helper()
		w, err := LoadWorkspace(context.Background(), s, dir, true, reveal)
		if err != nil {
			t.Fatal(err)
		}
		return w
	}
	w := load(s, false)
	if w.Automatic || len(w.Folders) != 2 || len(w.Hidden) != 1 || len(w.Projects) != 2 {
		t.Fatal(w)
	}
	a, b := w.Projects[0], w.Projects[1]
	if !a.Hidden || !a.Pinned || !a.Git.Pending || a.PortList() != ":5173" || b.Hidden || b.Path != other {
		t.Fatal(a, b)
	}
	if len(s.Targets) != 1 || s.Targets[0].Endpoints[0].Port != 5173 {
		t.Fatal("listener changed")
	}
	if !load(s, true).Projects[0].Hidden || load(s, true).Projects[0].Git.Pending {
		t.Fatal("revealing should request full Git without unhiding")
	}
	if _, err := Hide(dir, web, false); err != nil {
		t.Fatal(err)
	}
	if a := load(s, false).Projects[0]; a.Hidden || !a.Pinned {
		t.Fatal(a)
	}
	for _, path := range []string{custom, home} {
		if _, err := EditFolder(dir, path, false); err != nil {
			t.Fatal(err)
		}
	}
	if w := load(s, false); w.Automatic || len(w.Folders) != 0 || len(w.Projects) != 1 || w.Projects[0].Discovered {
		t.Fatal(w)
	}
	if err := ResetFolders(dir); err != nil {
		t.Fatal(err)
	}
	if w := load(s, false); !w.Automatic || len(w.Folders) != 1 || !w.Projects[0].Discovered {
		t.Fatal(w)
	}
	if err := os.Chmod(filepath.Join(dir, "hidden.json"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadWorkspace(context.Background(), s, dir, false, false); err == nil {
		t.Fatal("unsafe preferences accepted")
	}
	if w := load(demo.New().S, false); len(w.Hidden) != 0 || len(w.Folders) != 0 {
		t.Fatal("demo read real preferences")
	}
}

func TestCachedDiscoveryAndExclusions(t *testing.T) {
	home, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	dir := filepath.Join(home, ".portside")
	ctx := context.Background()
	repo := func(name string) string {
		path := filepath.Join(home, name)
		if err := os.MkdirAll(filepath.Join(path, ".git"), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(path, ".git", "HEAD"), []byte("ref: refs/heads/main\n"), 0600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	load := func(n int) Workspace {
		t.Helper()
		w, err := LoadWorkspace(ctx, model.Snapshot{Source: "live"}, dir, false, false)
		if err != nil || len(w.Projects) != n {
			t.Fatalf("expected %d projects, got %+v (%v)", n, w, err)
		}
		return w
	}
	load(0)
	first := repo("arbitrary/team/deep/path/first")
	load(0)
	if n, err := Index(ctx, dir, true); err != nil || n != 1 {
		t.Fatal(n, err)
	}
	second := repo("arbitrary-other/second")
	if err := os.WriteFile(filepath.Join(first, ".git", "HEAD"), []byte("ref: refs/heads/topic\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if w := load(1); w.Projects[0].Branch != "topic" {
		t.Fatal("branch was cached")
	}
	stop, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := Index(stop, dir, true); err != context.Canceled {
		t.Fatal(err)
	}
	load(1)
	skip := filepath.Join(home, "arbitrary")
	if _, err := Exclude(dir, skip, true); err != nil {
		t.Fatal(err)
	}
	if w := load(1); w.Projects[0].Path != second || len(w.Exclusions) != 1 {
		t.Fatal(w)
	}
	if _, err := Pin(dir, first, true); err != nil {
		t.Fatal(err)
	}
	if w := load(2); !w.Projects[0].Pinned || w.Projects[0].Discovered {
		t.Fatal(w)
	}
	if _, err := Exclude(dir, skip, false); err != nil {
		t.Fatal(err)
	}
	if w := load(2); !w.Projects[0].Discovered {
		t.Fatal(w)
	}
	if err := os.Rename(second, second+"-moved"); err != nil {
		t.Fatal(err)
	}
	load(1)
	if err := os.WriteFile(filepath.Join(dir, indexFile), []byte("bad"), 0600); err != nil {
		t.Fatal(err)
	}
	load(2)
}

func TestListenersBypassIndexWithoutBypassingVisibility(t *testing.T) {
	const path = "/other/repo"
	w := Workspace{Hidden: []string{path}, Projects: []Project{{Path: "/home/idle", Branch: "main", Discovered: true, Git: &Status{Changed: 2}}}}
	s := model.Snapshot{Source: "live", Targets: []model.Target{{Root: model.Ptr(path), Branch: model.Ptr("topic"), Endpoints: []model.Endpoint{{Port: 7090}}}}}
	w.Projects = w.WithListeners(s)
	if len(w.Projects) != 2 || w.Projects[0].Path != path || !w.Projects[0].Hidden || w.Projects[0].PortList() != ":7090" || !w.Projects[0].Git.Pending {
		t.Fatal(w)
	}
	items := w.WithListeners(model.Snapshot{})
	if len(items) != 1 || items[0].Git.Changed != 2 {
		t.Fatal(items)
	}
}

func TestCachedAncestorBecomesSymlink(t *testing.T) {
	home, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	dir := filepath.Join(home, ".portside")
	path := filepath.Join(home, "parent")
	root := filepath.Join(path, "repo")
	if err := os.MkdirAll(filepath.Join(root, ".git"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".git", "HEAD"), []byte("ref: refs/heads/main\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if n, err := Index(context.Background(), dir, false); err != nil || n != 1 {
		t.Fatal(n, err)
	}
	if err := os.Rename(path, path+"-moved"); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(path+"-moved", path); err != nil {
		t.Fatal(err)
	}
	w, err := LoadWorkspace(context.Background(), model.Snapshot{Source: "live"}, dir, false, false)
	if err != nil || len(w.Projects) != 0 {
		t.Fatal(w, err)
	}
}

func TestFolderVisibilityAcrossScans(t *testing.T) {
	home, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	dir := filepath.Join(home, ".portside")
	repo := func(name string) string {
		root := filepath.Join(home, name)
		if err := os.MkdirAll(filepath.Join(root, ".git"), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, ".git", "HEAD"), []byte("ref: refs/heads/main\n"), 0600); err != nil {
			t.Fatal(err)
		}
		return root
	}
	first := repo("team/a")
	nested := repo("team/tools/b")
	sibling := repo("team-old/c")
	folder := filepath.Dir(first)
	if _, err := Pin(dir, first, true); err != nil {
		t.Fatal(err)
	}
	if _, err := Hide(dir, first, true); err != nil {
		t.Fatal(err)
	}
	if _, err := HideFolder(dir, folder, true); err != nil {
		t.Fatal(err)
	}
	load := func() Workspace {
		t.Helper()
		w, err := LoadWorkspace(context.Background(), model.Snapshot{Source: "live"}, dir, false, false)
		if err != nil {
			t.Fatal(err)
		}
		return w
	}
	hidden := func(items []Project, path string) bool {
		t.Helper()
		for _, p := range items {
			if p.Path == path {
				return p.Hidden
			}
		}
		t.Fatalf("missing %s", path)
		return false
	}
	w := load()
	if len(w.HiddenFolders) != 1 || !hidden(w.Projects, nested) || hidden(w.Projects, sibling) || !w.Projects[0].Pinned || !w.Projects[0].Git.Pending {
		t.Fatal(w)
	}
	later := repo("team/new")
	live := w.WithListeners(model.Snapshot{Targets: []model.Target{{Root: &later, Endpoints: []model.Endpoint{{Port: 4010}}}}})
	if !hidden(live, later) {
		t.Fatal("live project bypassed folder visibility")
	}
	if _, err := Index(context.Background(), dir, true); err != nil {
		t.Fatal(err)
	}
	if !hidden(load().Projects, later) {
		t.Fatal("rescan lost folder visibility")
	}
	if _, err := HideFolder(dir, filepath.Dir(nested), true); err != nil {
		t.Fatal(err)
	}
	if _, err := HideFolder(dir, folder, false); err != nil {
		t.Fatal(err)
	}
	restored := load()
	if !hidden(restored.Projects, first) || !hidden(restored.Projects, nested) || hidden(restored.Projects, later) || !restored.Projects[0].Pinned {
		t.Fatal(restored)
	}
}

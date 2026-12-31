package project

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"

	"golang.org/x/sys/unix"

	"lightkeeper/internal/service"
)

// Cache only root paths. Branches, listeners, pins and visibility can change
// between views and are always read separately.
const indexFile = "worktrees-v1.json"
const indexLimit = 8 << 20

type index struct {
	Search
	Roots []string `json:"roots"`
}

func (s Search) cached(dir string) ([]string, error) {
	data, err := readLocal(dir, indexFile, indexLimit)
	if err != nil || data == nil {
		return nil, err
	}
	var saved index
	if len(data) > indexLimit || json.Unmarshal(data, &saved) != nil ||
		len(saved.Roots) > 4096 || !slices.Equal(saved.Folders, s.Folders) ||
		!slices.Equal(saved.Exclusions, s.Exclusions) {
		return nil, nil
	}
	for _, root := range saved.Roots {
		if !validPath(root) || s.excluded(root) || !slices.ContainsFunc(s.Folders, func(base string) bool {
			return root == base || strings.HasPrefix(root, base+"/")
		}) {
			return nil, nil
		}
	}
	return saved.Roots, nil
}

// The app and CLI may start together. Only one process needs to build a
// missing index. Readers keep using the last complete file during a rescan.
func (s Search) roots(ctx context.Context, dir string, force bool) ([]string, error) {
	if !force {
		if roots, err := s.cached(dir); err != nil || roots != nil {
			return roots, err
		}
	}
	if err := os.Mkdir(dir, 0700); err != nil && !os.IsExist(err) {
		return nil, err
	}
	if err := service.Private(dir, os.ModeDir, 0700); err != nil {
		return nil, err
	}
	path := filepath.Join(dir, "worktrees.lock")
	lock, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0600)
	if err != nil {
		return nil, err
	}
	defer lock.Close()
	if err := service.Private(path, 0, 0600); err != nil {
		return nil, err
	}
	if err := unix.Flock(int(lock.Fd()), unix.LOCK_EX); err != nil {
		return nil, err
	}
	if !force {
		if roots, err := s.cached(dir); err != nil || roots != nil {
			return roots, err
		}
	}
	roots, err := discover(ctx, s)
	if err != nil {
		return nil, err
	}
	if err := writeLocal(dir, indexFile, index{s, roots}, indexLimit); err != nil {
		return nil, err
	}
	return roots, nil
}

func searchSettings(dir string) (Search, bool, error) {
	folders, automatic, err := Folders(dir)
	if err != nil {
		return Search{}, false, err
	}
	excluded, err := Exclusions(dir)
	return Search{folders, excluded}, automatic, err
}

func Index(ctx context.Context, dir string, force bool) (int, error) {
	s, _, err := searchSettings(dir)
	if err != nil {
		return 0, err
	}
	roots, err := s.roots(ctx, dir, force)
	return len(roots), err
}

func branches(ctx context.Context, roots []string) map[string]string {
	found := make(map[string]string, len(roots))
	// A folder may have been replaced by a symlink since discovery. Check
	// each ancestor once before opening any cached paths below it.
	checked := map[string]bool{"/": true}
	var local func(string) bool
	local = func(path string) bool {
		if ok, known := checked[path]; known {
			return ok
		}
		if !local(filepath.Dir(path)) {
			return false
		}
		info, err := os.Lstat(path)
		ok := err == nil && info.IsDir() && !dataless(info)
		checked[path] = ok
		return ok
	}
	for _, path := range roots {
		if ctx.Err() != nil {
			break
		}
		if !local(path) {
			continue
		}
		if root, branch := Resolve(path); root == path {
			found[root] = branch
		}
	}
	return found
}

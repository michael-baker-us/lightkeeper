package project

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"

	"golang.org/x/sys/unix"

	"lightkeeper/internal/model"
)

func defaultFolders() []string {
	home, err := os.UserHomeDir()
	if err == nil && validPath(home) {
		if real, err := filepath.EvalSymlinks(home); err == nil && validPath(real) {
			return []string{real}
		}
	}
	return []string{}
}

// Avoid materializing File Provider placeholders when looking at directories
// or reading a worktree's .git file and HEAD.
func dataless(info os.FileInfo) bool {
	st, ok := info.Sys().(*syscall.Stat_t)
	return ok && st.Flags&unix.SF_DATALESS != 0
}

func skipDirectory(name string) bool {
	if strings.HasPrefix(name, ".") || model.Clean(name) != name {
		return true
	}
	lower := strings.ToLower(name)
	switch lower {
	case "node_modules", "vendor", "target", "build", "dist", "deriveddata", "venv", "__pycache__", "bower_components", "coverage", "caches", "cache", "pods", "$recycle.bin":
		return true
	}
	for _, suffix := range []string{".app", ".bundle", ".framework", ".photoslibrary", ".photolibrary", ".backupbundle", ".sparsebundle", ".xcodeproj", ".xcworkspace"} {
		if strings.HasSuffix(lower, suffix) {
			return true
		}
	}
	return false
}

type Search struct {
	Folders    []string `json:"folders"`
	Exclusions []string `json:"exclusions"`
}

func (s Search) excluded(path string) bool {
	for _, skip := range s.Exclusions {
		if path == skip || strings.HasPrefix(path, skip+"/") {
			return true
		}
	}
	return false
}

// Visit directories in small batches. Never start Git, follow directory
// symlinks or descend inside a worktree. An explicit root can be a worktree.
func discover(ctx context.Context, search Search) ([]string, error) {
	homes := defaultFolders()
	system := ""
	if len(homes) > 0 {
		system = filepath.Join(homes[0], "Library")
	}
	var pending []string
	for _, root := range search.Folders {
		if !search.excluded(root) {
			pending = append(pending, root)
		}
	}
	roots := []string{}
	for len(pending) > 0 {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		path := pending[len(pending)-1]
		pending = pending[:len(pending)-1]
		if system != "" && (path == system || strings.HasPrefix(path, system+"/")) {
			continue
		}
		info, err := os.Lstat(path)
		if err != nil || !info.IsDir() || dataless(info) {
			continue
		}
		if _, err := os.Lstat(filepath.Join(path, ".git")); err == nil {
			if root, _ := Resolve(path); root == path {
				roots = append(roots, root)
				if len(roots) > 4096 {
					return nil, errors.New("more than 4,096 repositories · exclude a folder and rescan")
				}
			}
			// Some users track dotfiles in their home repository.
			if !slices.Contains(homes, path) {
				continue
			}
		} else if !os.IsNotExist(err) {
			continue
		}
		dir, err := os.Open(path)
		if err != nil {
			continue
		}
		for ctx.Err() == nil {
			entries, err := dir.ReadDir(128)
			for _, entry := range entries {
				if !entry.IsDir() || skipDirectory(entry.Name()) {
					continue
				}
				child := filepath.Join(path, entry.Name())
				if !search.excluded(child) {
					pending = append(pending, child)
				}
			}
			if err != nil {
				break
			}
		}
		dir.Close()
	}
	slices.Sort(roots)
	return slices.Compact(roots), ctx.Err()
}

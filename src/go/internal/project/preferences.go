package project

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"syscall"

	"golang.org/x/sys/unix"

	"lightkeeper/internal/model"
	"lightkeeper/internal/service"
)

// Preserve the original projects.json pin list. The lists have
// separate lifetimes: unpinning, hiding and removing a search root are
// independent actions, none of which touches the working tree.
type pathList struct {
	file  string
	limit int
}

var (
	pins          = pathList{"projects.json", 64}
	hidden        = pathList{"hidden.json", 1024}
	hiddenFolders = pathList{"hidden-folders.json", 256}
	folders       = pathList{"folders.json", 64}
	exclusions    = pathList{"exclusions.json", 256}
)

func readLocal(dir, file string, limit int64) ([]byte, error) {
	if err := service.Private(dir, os.ModeDir, 0700); os.IsNotExist(err) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	path := filepath.Join(dir, file)
	if err := service.Private(path, 0, 0600); os.IsNotExist(err) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(io.LimitReader(f, limit+1))
}

// nil means unconfigured. An explicit [] disables automatic discovery.
func (l pathList) read(dir string) ([]string, error) {
	b, err := readLocal(dir, l.file, 1<<20)
	if err != nil || b == nil {
		return nil, err
	}
	var paths []string
	invalid := fmt.Errorf("invalid %s · check project preferences", l.file)
	if len(b) > 1<<20 || json.Unmarshal(b, &paths) != nil || paths == nil || len(paths) > l.limit {
		return nil, invalid
	}
	seen := map[string]bool{}
	for _, path := range paths {
		if !validPath(path) || seen[path] {
			return nil, invalid
		}
		seen[path] = true
	}
	return paths, nil
}

func validPath(path string) bool {
	return filepath.IsAbs(path) && path != "/" && filepath.Clean(path) == path && model.Clean(path) == path
}

func preferencePath(path string) (string, error) {
	if path == "" {
		return "", errors.New("choose a directory")
	}
	absolute, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	if canonical, err := filepath.EvalSymlinks(absolute); err == nil {
		absolute = canonical
	} else if parent, err := filepath.EvalSymlinks(filepath.Dir(absolute)); err == nil {
		// A removed worktree may have lived below a symlink, such as /tmp.
		absolute = filepath.Join(parent, filepath.Base(absolute))
	}
	if !validPath(absolute) {
		return "", errors.New("choose a valid project directory")
	}
	return absolute, nil
}

func (l pathList) edit(dir, path string, add bool) (string, error) {
	absolute, err := preferencePath(path)
	if err != nil {
		return "", err
	}
	if add {
		if info, err := os.Stat(absolute); err != nil || !info.IsDir() {
			return "", errors.New("choose an existing project directory")
		}
	}
	if l == pins || l == hidden {
		if root, _ := Resolve(absolute); root != "" {
			absolute = root
		} else if l == pins && add {
			return "", errors.New("choose a local Git worktree")
		}
	}
	err = withLock(dir, func() error {
		paths, err := l.read(dir)
		if err != nil {
			return err
		}
		if l == folders && paths == nil {
			paths = defaultFolders()
		}
		i := slices.Index(paths, absolute)
		if add {
			if i >= 0 {
				return nil
			}
			if len(paths) >= l.limit {
				return fmt.Errorf("limit of %d entries reached for %s", l.limit, l.file)
			}
			paths = append(paths, absolute)
		} else {
			if i < 0 {
				return fmt.Errorf("directory is not listed in %s", l.file)
			}
			paths = slices.Delete(paths, i, i+1)
		}
		return writeLocal(dir, l.file, paths, 1<<20)
	})
	return absolute, err
}

func writeLocal(dir, file string, value any, limit int) error {
	b, err := json.Marshal(value)
	if err != nil {
		return err
	}
	if len(b) > limit {
		return errors.New("project preferences too large")
	}
	tmp, err := os.CreateTemp(dir, ".projects-")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(b)
	if err == nil {
		err = tmp.Sync()
	}
	if e := tmp.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	return os.Rename(tmp.Name(), filepath.Join(dir, file))
}

// Lock the directory across read/modify/rename, independently of schedules.
func withLock(dir string, change func() error) error {
	if err := os.Mkdir(dir, 0700); err != nil && !os.IsExist(err) {
		return err
	}
	if err := service.Private(dir, os.ModeDir, 0700); err != nil {
		return err
	}
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer d.Close()
	if err := unix.Flock(int(d.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
		return errors.New("project list busy · retry")
	}
	return change()
}

func Pins(dir string) ([]string, error)                     { return pins.read(dir) }
func Pin(dir, path string, add bool) (string, error)        { return pins.edit(dir, path, add) }
func Hide(dir, path string, add bool) (string, error)       { return hidden.edit(dir, path, add) }
func EditFolder(dir, path string, add bool) (string, error) { return folders.edit(dir, path, add) }

func Folders(dir string) ([]string, bool, error) {
	paths, err := folders.read(dir)
	if err == nil && paths == nil {
		return defaultFolders(), true, nil
	}
	return paths, false, err
}

func ResetFolders(dir string) error {
	return withLock(dir, func() error {
		path := filepath.Join(dir, folders.file)
		if err := service.Private(path, 0, 0600); os.IsNotExist(err) {
			return nil
		} else if err != nil {
			return err
		}
		return os.Remove(path)
	})
}

func Exclusions(dir string) ([]string, error) {
	paths, err := exclusions.read(dir)
	if paths == nil {
		paths = []string{}
	}
	return paths, err
}
func Exclude(dir, path string, add bool) (string, error) { return exclusions.edit(dir, path, add) }

// Keep folder visibility separate from both individual worktrees and search
// exclusions. A hidden subtree remains indexed and can be revealed instantly.
func HiddenFolders(dir string) ([]string, error) {
	paths, err := hiddenFolders.read(dir)
	if paths == nil {
		paths = []string{}
	}
	return paths, err
}

func HideFolder(dir, path string, add bool) (string, error) {
	return hiddenFolders.edit(dir, path, add)
}

package project

import (
	"encoding/json"
	"errors"
	"path/filepath"
	"slices"
	"unicode/utf8"

	"lightkeeper/internal/model"
)

var filePins = pathList{"file-pins.json", 1024}

// Keep the user-facing path (including a symlink), just like EditFiles.
// Pinning neither adds a shortcut nor opens the file.
func PinFile(dir, path string, add bool) error {
	absolute, err := filepath.Abs(path)
	if err != nil || path == "" || !validPath(absolute) || !utf8.ValidString(absolute) {
		return errors.New("choose a valid file path")
	}
	return withLock(dir, func() error {
		paths, err := filePins.read(dir)
		if err != nil {
			return err
		}
		if add {
			files, err := DeveloperFiles(dir)
			if err != nil {
				return err
			}
			if !slices.ContainsFunc(files, func(f DeveloperFile) bool { return f.Path == absolute }) {
				return errors.New("choose a file listed in Files")
			}
		}
		return savePin(dir, filePins, paths, absolute, add)
	})
}

// Pins identify a reusable listener, never a process to signal. A worktree
// can change runtimes. Elsewhere require both its directory and executable.
type PortPin struct {
	Port       int    `json:"port"`
	Project    string `json:"project,omitempty"`
	Directory  string `json:"directory,omitempty"`
	Executable string `json:"executable,omitempty"`
}

func ListenerPin(t model.Target, port int) PortPin {
	if t.Root != nil && *t.Root != "" {
		return PortPin{Port: port, Project: *t.Root}
	}
	p := PortPin{Port: port, Executable: t.Executable}
	if t.CWD != nil {
		p.Directory = *t.CWD
	}
	return p
}

func (p PortPin) valid() bool {
	if p.Port < 1 || p.Port > 65535 {
		return false
	}
	if p.Project != "" {
		return validPath(p.Project) && p.Directory == "" && p.Executable == ""
	}
	return p.Executable != "" && model.Clean(p.Executable) == p.Executable && (p.Directory == "/" || validPath(p.Directory))
}

var portPins = pathList{"port-pins.json", 1024}

func PortPins(dir string) ([]PortPin, error) {
	data, err := readLocal(dir, portPins.file, 1<<20)
	if err != nil || data == nil {
		return []PortPin{}, err
	}
	var pins []PortPin
	if len(data) > 1<<20 || json.Unmarshal(data, &pins) != nil || pins == nil || len(pins) > portPins.limit ||
		slices.ContainsFunc(pins, func(p PortPin) bool { return !p.valid() }) {
		return nil, errors.New("invalid port-pins.json")
	}
	return pins, nil
}

func PinPort(dir string, pin PortPin, add bool) error {
	if !pin.valid() {
		return errors.New("cannot pin a port without a project or working directory")
	}
	return withLock(dir, func() error {
		pins, err := PortPins(dir)
		if err != nil {
			return err
		}
		return savePin(dir, portPins, pins, pin, add)
	})
}

func savePin[T comparable](dir string, list pathList, pins []T, pin T, add bool) error {
	idx := slices.Index(pins, pin)
	if (idx >= 0) == add {
		return nil
	}
	if add {
		if len(pins) >= list.limit {
			return errors.New("pin limit reached")
		}
		pins = append(pins, pin)
	} else {
		pins = slices.Delete(pins, idx, idx+1)
	}
	return writeLocal(dir, list.file, pins, 1<<20)
}

package project

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"unicode/utf8"
)

// File references never include file contents. Preserve symlink paths so a
// dotfile managed by a tool can change targets without losing its shortcut.
type DeveloperFile struct {
	Path       string `json:"path"`
	Tool       string `json:"tool"`
	Added      bool   `json:"added"`
	Available  bool   `json:"available"`
	Pinned     bool   `json:"pinned"`
	Kind       string `json:"kind,omitempty"`
	SizeBytes  *int64 `json:"sizeBytes,omitempty"`
	ModifiedAt *int64 `json:"modifiedAt,omitempty"`
}

var addedFiles = pathList{"files.json", 1024}

func fileDefaults() ([]DeveloperFile, error) {
	home, err := os.UserHomeDir()
	if err != nil || !filepath.IsAbs(home) {
		return nil, errors.New("could not locate home directory")
	}
	config := os.Getenv("XDG_CONFIG_HOME")
	if !filepath.IsAbs(config) {
		config = filepath.Join(home, ".config")
	}
	var files []DeveloperFile
	seen := make(map[string]bool)
	add := func(tool string, paths ...string) {
		for _, path := range paths {
			if path == "" {
				continue
			}
			if !filepath.IsAbs(path) {
				path = filepath.Join(home, path)
			}
			path = filepath.Clean(path)
			if seen[path] || !validPath(path) || !utf8.ValidString(path) {
				continue
			}
			seen[path] = true
			files = append(files, DeveloperFile{Path: path, Tool: tool})
		}
	}
	add("npm", ".npmrc")
	add("npm global", "/opt/homebrew/etc/npmrc", "/usr/local/etc/npmrc", "/etc/npmrc", ".npm-global/etc/npmrc")
	for _, name := range []string{"npm_config_userconfig", "NPM_CONFIG_USERCONFIG", "npm_config_globalconfig", "NPM_CONFIG_GLOBALCONFIG", "npm_config_prefix", "NPM_CONFIG_PREFIX", "NVM_BIN"} {
		path := os.Getenv(name)
		if !filepath.IsAbs(path) {
			continue
		}
		switch strings.ToLower(name) {
		case "npm_config_prefix":
			add("npm global", filepath.Join(path, "etc/npmrc"))
		case "nvm_bin":
			add("npm global", filepath.Join(filepath.Dir(path), "etc/npmrc"))
		case "npm_config_globalconfig":
			add("npm global", path)
		default:
			add("npm", path)
		}
	}
	add("Git", ".gitconfig", ".gitignore_global", filepath.Join(config, "git/config"), filepath.Join(config, "git/ignore"))
	add("GitHub CLI", filepath.Join(config, "gh/config.yml"))
	add("SSH", ".ssh/config")
	add("Zsh", ".zshrc", ".zprofile", ".zshenv")
	add("Bash", ".bashrc", ".bash_profile")
	add("Shell", ".profile")
	add("Fish", filepath.Join(config, "fish/config.fish"))
	add("Starship", filepath.Join(config, "starship.toml"))
	add("Yarn", ".yarnrc", ".yarnrc.yml")
	add("Node", ".nvmrc", ".node-version")
	add("asdf", ".tool-versions")
	add("mise", filepath.Join(config, "mise/config.toml"))
	add("pip", ".pip/pip.conf", "Library/Application Support/pip/pip.conf", filepath.Join(config, "pip/pip.conf"))
	add("Cargo", ".cargo/config.toml", ".cargo/config")
	add("Gradle", ".gradle/gradle.properties")
	add("Maven", ".m2/settings.xml")
	add("Docker", ".docker/config.json")
	add("Kubernetes", ".kube/config")
	add("AWS", ".aws/config")
	add("EditorConfig", ".editorconfig")
	add("Vim", ".vimrc")
	add("Neovim", filepath.Join(config, "nvim/init.lua"), filepath.Join(config, "nvim/init.vim"))
	add("VS Code", "Library/Application Support/Code/User/settings.json", "Library/Application Support/Code/User/keybindings.json")
	ai, err := aiDefaults()
	for _, f := range ai {
		if !seen[f.Path] {
			seen[f.Path] = true
			files = append(files, f)
		}
	}
	return files, err
}

func (f DeveloperFile) Name() string {
	if f.Kind == "Skill" {
		return filepath.Base(filepath.Dir(f.Path))
	}
	return filepath.Base(f.Path)
}

func regularFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

// DeveloperFiles is on demand and never reads file contents.
func DeveloperFiles(dir string) ([]DeveloperFile, error) {
	defaults, err := fileDefaults()
	if err != nil {
		return nil, err
	}
	paths, err := addedFiles.read(dir)
	if err != nil {
		return nil, err
	}
	pinned, err := filePins.read(dir)
	if err != nil {
		return nil, err
	}
	known := make(map[string]DeveloperFile, len(defaults))
	for _, f := range defaults {
		known[f.Path] = f
	}
	files := make([]DeveloperFile, 0, len(paths)+len(defaults))
	// Multiple assistants can link the very same file. Keep a pinned
	// shortcut when possible and never merge distinct files by name.
	skills := make(map[[2]uint64]int)
	add := func(f DeveloperFile) {
		info, err := os.Stat(f.Path)
		f.Available = err == nil && info.Mode().IsRegular()
		if !f.Available && !f.Added {
			return
		}
		if f.Available {
			f.SizeBytes = new(info.Size())
			f.ModifiedAt = new(info.ModTime().Unix())
		}
		f.Pinned = slices.Contains(pinned, f.Path)
		if f.Available && f.Kind == "Skill" {
			stat := info.Sys().(*syscall.Stat_t)
			id := [2]uint64{uint64(stat.Dev), uint64(stat.Ino)}
			if index, ok := skills[id]; ok {
				if f.Pinned && !files[index].Pinned {
					files[index] = f
				}
				files[index].Tool = "Shared Skills"
				return
			}
			skills[id] = len(files)
		}
		files = append(files, f)
	}
	for _, path := range paths {
		f := known[path]
		f.Path, f.Added = path, true
		add(f)
		delete(known, path)
	}
	for _, f := range defaults {
		if _, ok := known[f.Path]; ok {
			add(f)
		}
	}
	return files, nil
}

func EditFiles(dir string, paths []string, add bool) error {
	defaults, err := fileDefaults()
	if err != nil {
		return err
	}
	return withLock(dir, func() error {
		saved, err := addedFiles.read(dir)
		if err != nil {
			return err
		}
		for _, path := range paths {
			absolute, err := filepath.Abs(path)
			if err != nil || path == "" || !validPath(absolute) || !utf8.ValidString(absolute) {
				return errors.New("choose a valid file path")
			}
			index := slices.Index(saved, absolute)
			if !add {
				if index < 0 {
					return fmt.Errorf("only added files can be removed: %s", absolute)
				}
				saved = slices.Delete(saved, index, index+1)
				continue
			}
			if !regularFile(absolute) {
				return fmt.Errorf("choose an existing regular file: %s", absolute)
			}
			if index >= 0 || slices.ContainsFunc(defaults, func(f DeveloperFile) bool { return f.Path == absolute }) {
				continue
			}
			if len(saved) >= addedFiles.limit {
				return fmt.Errorf("limit of %d added files reached", addedFiles.limit)
			}
			saved = append(saved, absolute)
		}
		if saved == nil {
			return nil
		}
		return writeLocal(dir, addedFiles.file, saved, 1<<20)
	})
}

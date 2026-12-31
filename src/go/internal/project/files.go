package project

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"
)

// File references never include file contents. Preserve symlink paths so a
// dotfile managed by a tool can change targets without losing its shortcut.
type DeveloperFile struct {
	Path      string `json:"path"`
	Tool      string `json:"tool"`
	Added     bool   `json:"added"`
	Available bool   `json:"available"`
	Pinned    bool   `json:"pinned"`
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
	return files, nil
}

func regularFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

// DeveloperFiles checks a fixed set of paths on demand, never a directory tree.
func DeveloperFiles(dir string) ([]DeveloperFile, error) {
	defaults, err := fileDefaults()
	if err != nil {
		return nil, err
	}
	paths, err := addedFiles.read(dir)
	if err != nil {
		return nil, err
	}
	files := make([]DeveloperFile, 0, len(paths)+len(defaults))
	for _, path := range paths {
		files = append(files, DeveloperFile{Path: path, Added: true, Available: regularFile(path)})
	}
	for _, file := range defaults {
		if !slices.Contains(paths, file.Path) && regularFile(file.Path) {
			file.Available = true
			files = append(files, file)
		}
	}
	pinned, err := filePins.read(dir)
	if err != nil {
		return nil, err
	}
	for i := range files {
		files[i].Pinned = slices.Contains(pinned, files[i].Path)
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

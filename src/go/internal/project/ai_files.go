package project

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

// Named templates accept a single name between the parent path and suffix.
// All destinations come from the helper, never arbitrary paths from the UI.
type FileTemplate struct {
	ID         string `json:"id"`
	Tool       string `json:"tool"`
	Kind       string `json:"kind"`
	Path       string `json:"path"`
	Suffix     string `json:"suffix"`
	detectOnly bool
}

func aiTemplates() ([]FileTemplate, error) {
	home, err := os.UserHomeDir()
	if err != nil || !filepath.IsAbs(home) {
		return nil, errors.New("could not locate home directory")
	}
	var templates []FileTemplate
	addTool := func(id, tool, folder, env string, entries ...FileTemplate) {
		root := filepath.Join(home, folder)
		if override := os.Getenv(env); env != "" && filepath.IsAbs(override) {
			root = filepath.Clean(override)
		}
		if !validPath(root) || !utf8.ValidString(root) {
			return
		}
		for _, t := range entries {
			t.ID = id + "-" + t.ID
			t.Tool = tool
			t.Path = filepath.Join(root, t.Path)
			templates = append(templates, t)
		}
	}
	instructions := func(name string) FileTemplate {
		return FileTemplate{ID: "instructions", Kind: "Instructions", Path: name}
	}
	settings := func(name string) FileTemplate { return FileTemplate{ID: "settings", Kind: "Settings", Path: name} }
	rules := func(folder, suffix string) FileTemplate {
		return FileTemplate{ID: "rule", Kind: "Rule", Path: folder, Suffix: suffix}
	}
	skills := FileTemplate{ID: "skill", Kind: "Skill", Path: "skills", Suffix: "/SKILL.md"}
	// Prefer the shared path when a tool links to the same skill.
	addTool("shared", "Shared Skills", ".agents", "", skills)
	addTool("claude", "Claude Code", ".claude", "CLAUDE_CONFIG_DIR",
		instructions("CLAUDE.md"), settings("settings.json"), rules("rules", ".md"), skills)
	addTool("codex", "Codex", ".codex", "CODEX_HOME",
		instructions("AGENTS.md"), settings("config.toml"),
		FileTemplate{ID: "override", Kind: "Instructions", Path: "AGENTS.override.md", detectOnly: true},
		rules("rules", ".rules"), skills)
	addTool("copilot", "GitHub Copilot", ".copilot", "COPILOT_HOME",
		instructions("copilot-instructions.md"), settings("settings.json"),
		FileTemplate{ID: "config", Kind: "Settings", Path: "config.json", detectOnly: true},
		rules("instructions", ".instructions.md"), skills)
	addTool("cursor", "Cursor", ".cursor", "",
		settings("cli-config.json"), rules("rules", ".mdc"), skills)
	addTool("gemini", "Gemini CLI", ".gemini", "",
		instructions("GEMINI.md"), settings("settings.json"), skills)
	return templates, nil
}

func MissingTemplates() ([]FileTemplate, error) {
	templates, err := aiTemplates()
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(templates, func(t FileTemplate) bool {
		if t.detectOnly {
			return true
		}
		if t.Suffix != "" {
			return false
		}
		_, err := os.Lstat(t.Path)
		return !os.IsNotExist(err)
	}), nil
}

// Inspect only the rule and skill locations. Never walk scripts or assets
// inside a skill. A linked skill is checked only for its SKILL.md entry.
func aiDefaults() ([]DeveloperFile, error) {
	templates, err := aiTemplates()
	if err != nil {
		return nil, err
	}
	var files []DeveloperFile
	for _, t := range templates {
		add := func(path string) {
			if validPath(path) && utf8.ValidString(path) {
				files = append(files, DeveloperFile{Tool: t.Tool, Path: path, Kind: t.Kind})
			}
		}
		if t.Suffix == "" {
			add(t.Path)
			continue
		}
		budget := 2048
		var scan func(string, int)
		scan = func(dir string, depth int) {
			if budget <= 0 {
				return
			}
			info, err := os.Stat(dir)
			if err != nil || !info.IsDir() {
				return
			}
			f, err := os.Open(dir)
			if err != nil {
				return
			}
			entries, _ := f.ReadDir(budget)
			f.Close()
			budget -= len(entries)
			slices.SortFunc(entries, func(a, b os.DirEntry) int { return strings.Compare(a.Name(), b.Name()) })
			for _, entry := range entries {
				name := entry.Name()
				if strings.HasPrefix(name, ".") {
					continue
				}
				path := filepath.Join(dir, name)
				if t.Kind == "Skill" {
					if entry.IsDir() || entry.Type()&os.ModeSymlink != 0 {
						add(filepath.Join(path, "SKILL.md"))
					}
				} else if entry.IsDir() {
					if depth < 6 {
						scan(path, depth+1)
					}
				} else if strings.HasSuffix(name, t.Suffix) {
					add(path)
				}
			}
		}
		scan(t.Path, 0)
	}
	return files, nil
}

var aiName = regexp.MustCompile("^[a-z0-9]+(-[a-z0-9]+)*$")

func CreateAIFile(id, name string) (string, error) {
	templates, err := aiTemplates()
	if err != nil {
		return "", err
	}
	for _, t := range templates {
		if t.ID != id || t.detectOnly {
			continue
		}
		dir, relative := filepath.Split(t.Path)
		if t.Suffix != "" {
			if !aiName.MatchString(name) || len(name) > 64 {
				return "", errors.New("use up to 64 lowercase letters, digits and single hyphens")
			}
			dir, relative = t.Path, name+t.Suffix
		} else if name != "" {
			return "", errors.New("this file has a fixed name")
		}
		body := ""
		switch {
		case t.Kind == "Skill":
			body = fmt.Sprintf("---\nname: %q\ndescription: Describe when to use this skill.\n---\n\n# %s\n\n", name, name)
		case strings.HasSuffix(relative, ".json"):
			body = "{}\n"
		}
		if err := os.MkdirAll(dir, 0700); err != nil {
			return "", err
		}
		root, err := os.OpenRoot(dir)
		if err != nil {
			return "", err
		}
		defer root.Close()
		if t.Kind == "Skill" {
			if err := root.MkdirAll(name, 0700); err != nil {
				return "", err
			}
		}
		f, err := root.OpenFile(relative, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if os.IsExist(err) {
			return "", errors.New("file already exists. Refresh Files to open it")
		}
		if err != nil {
			return "", err
		}
		_, err = f.WriteString(body)
		if closeErr := f.Close(); err == nil {
			err = closeErr
		}
		if err != nil {
			return "", err
		}
		return filepath.Join(dir, relative), nil
	}
	return "", errors.New("unknown template. Run lightkeeper files templates")
}

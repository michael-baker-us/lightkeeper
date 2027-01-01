package project

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func aiHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	for _, key := range []string{"CODEX_HOME", "CLAUDE_CONFIG_DIR", "COPILOT_HOME"} {
		t.Setenv(key, "")
	}
	return home
}

func TestDiscoverAIToolFiles(t *testing.T) {
	home := aiHome(t)
	t.Setenv("CODEX_HOME", filepath.Join(home, "custom codex"))
	t.Setenv("CLAUDE_CONFIG_DIR", filepath.Join(home, "custom claude"))
	t.Setenv("COPILOT_HOME", filepath.Join(home, "custom copilot"))
	dir := filepath.Join(home, "prefs")
	makeFile := func(relative string) string {
		path := filepath.Join(home, relative)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("private-test-content"), 0600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	want := map[string]string{
		"custom codex/AGENTS.md": "Instructions", "custom codex/AGENTS.override.md": "Instructions", "custom codex/config.toml": "Settings", "custom codex/rules/default.rules": "Rule",
		"custom claude/CLAUDE.md": "Instructions", "custom claude/rules/site/components.md": "Rule",
		"custom copilot/copilot-instructions.md": "Instructions", "custom copilot/instructions/docs/style.instructions.md": "Rule",
		".cursor/cli-config.json": "Settings", ".cursor/rules/global.mdc": "Rule",
		".gemini/GEMINI.md": "Instructions", ".gemini/settings.json": "Settings",
		".agents/skills/review/SKILL.md": "Skill", ".cursor/skills/review/SKILL.md": "Skill",
	}
	for path := range want {
		makeFile(path)
	}
	for _, skip := range []string{"custom claude/skills/.system/private/SKILL.md", "custom codex/auth.json", "custom copilot/instructions/README.md", "custom copilot/skills/example/scripts/SKILL.md", ".codex/config.toml", ".gemini/oauth_creds.json"} {
		makeFile(skip)
	}
	linked := filepath.Join(home, "custom claude/skills/review")
	if err := os.Symlink(filepath.Join(home, ".agents/skills/review"), linked); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(home, "custom claude/rules"), filepath.Join(home, "custom claude/rules/loop")); err != nil {
		t.Fatal(err)
	}
	files, err := DeveloperFiles(dir)
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(files)
	if err != nil || strings.Contains(string(data), "private-test-content") {
		t.Fatal("file contents leaked")
	}
	for _, f := range files {
		if f.Kind == "" {
			continue
		}
		rel, _ := filepath.Rel(home, f.Path)
		if want[rel] != f.Kind || f.Added || !f.Available {
			t.Fatalf("unexpected: %+v", f)
		}
		if f.Kind == "Skill" && f.Name() != "review" {
			t.Fatal(f)
		}
		if strings.HasPrefix(rel, ".agents/") && f.Tool != "Shared Skills" {
			t.Fatal(f)
		}
		delete(want, rel)
	}
	if len(want) != 0 {
		t.Fatal(want)
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatal("created preferences during discovery")
	}
}

func TestCreateAIFile(t *testing.T) {
	home := aiHome(t)
	dir := filepath.Join(home, "prefs")
	for _, tc := range []struct{ id, name, path string }{
		{"codex-instructions", "", ".codex/AGENTS.md"},
		{"claude-settings", "", ".claude/settings.json"},
		{"copilot-rule", "docs", ".copilot/instructions/docs.instructions.md"},
		{"cursor-rule", "ui", ".cursor/rules/ui.mdc"},
		{"gemini-instructions", "", ".gemini/GEMINI.md"},
		{"shared-skill", "code-review", ".agents/skills/code-review/SKILL.md"},
	} {
		path, err := CreateAIFile(tc.id, tc.name)
		if err != nil || path != filepath.Join(home, tc.path) {
			t.Fatal(tc, err, path)
		}
		info, err := os.Stat(path)
		if err != nil || info.Mode().Perm() != 0600 {
			t.Fatal(err, info)
		}
		if tc.id == "shared-skill" {
			b, _ := os.ReadFile(path)
			if !strings.Contains(string(b), "name: \"code-review\"") || !strings.Contains(string(b), "description:") {
				t.Fatal(string(b))
			}
		}
		if tc.id == "claude-settings" {
			b, _ := os.ReadFile(path)
			if !json.Valid(b) {
				t.Fatal(string(b))
			}
		}
		if err := os.WriteFile(path, []byte("keep me"), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := CreateAIFile(tc.id, tc.name); err == nil {
			t.Fatal("overwrote", tc)
		}
		b, _ := os.ReadFile(path)
		if string(b) != "keep me" {
			t.Fatal("changed existing file")
		}
		if err := PinFile(dir, path, true); err != nil {
			t.Fatal(err)
		}
		files, err := DeveloperFiles(dir)
		if err != nil || !slices.ContainsFunc(files, func(f DeveloperFile) bool { return f.Path == path && f.Pinned && f.Kind != "" }) {
			t.Fatal(tc, err)
		}
	}
	templates, err := MissingTemplates()
	if err != nil || slices.ContainsFunc(templates, func(f FileTemplate) bool { return f.ID == "codex-instructions" || f.detectOnly }) {
		t.Fatal(err, templates)
	}
	for _, name := range []string{"", "..", "../escape", "a/b", "bad name", "a--b", strings.Repeat("a", 65)} {
		if _, err := CreateAIFile("codex-skill", name); err == nil {
			t.Fatal(name)
		}
	}
	for _, id := range []string{"missing", "codex-override", "../../file"} {
		if _, err := CreateAIFile(id, ""); err == nil {
			t.Fatal(id)
		}
	}
	link := filepath.Join(home, ".claude/CLAUDE.md")
	if err := os.Symlink(filepath.Join(home, "missing"), link); err != nil {
		t.Fatal(err)
	}
	if _, err := CreateAIFile("claude-instructions", ""); err == nil {
		t.Fatal("replaced symlink")
	}
	outside := t.TempDir()
	root := filepath.Join(home, ".agents/skills")
	if err := os.Symlink(outside, filepath.Join(root, "escape")); err != nil {
		t.Fatal(err)
	}
	if _, err := CreateAIFile("shared-skill", "escape"); err == nil {
		t.Fatal("wrote outside the skill directory")
	}
	if _, err := os.Stat(filepath.Join(outside, "SKILL.md")); !os.IsNotExist(err) {
		t.Fatal("followed linked skill outside the root")
	}
}

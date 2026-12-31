package project

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLinkedDetached(t *testing.T) {
	top := t.TempDir()
	root := filepath.Join(top, "linked tree 風")
	metadata := filepath.Join(top, "admin")
	dir := filepath.Join(root, "web", "src")
	for _, p := range []string{dir, metadata} {
		if err := os.MkdirAll(p, 0700); err != nil {
			t.Fatal(err)
		}
	}
	write := func(path, value string) {
		if err := os.WriteFile(path, []byte(value), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(root, ".git"), "gitdir: ../admin\n")
	write(filepath.Join(metadata, "HEAD"), strings.Repeat("c", 40))
	if r, b := Resolve(dir); r != root || b != "detached cccccccc" {
		t.Fatal(r, b)
	}
	write(filepath.Join(metadata, "HEAD"), "ref: refs/heads/changed")
	if r, b := Resolve(dir); r != root || b != "changed" {
		t.Fatal(r, b)
	}
	os.Mkdir(filepath.Join(dir, ".git"), 0700)
	write(filepath.Join(dir, ".git", "HEAD"), "ref: refs/heads/nested")
	if r, b := Resolve(dir); r != dir || b != "nested" {
		t.Fatal(r, b)
	}
}

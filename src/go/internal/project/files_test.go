package project

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestDeveloperFiles(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "xdg"))
	t.Setenv("NPM_CONFIG_PREFIX", filepath.Join(home, "node"))
	t.Setenv("NPM_CONFIG_USERCONFIG", filepath.Join(home, ".npmrc"))
	dir := filepath.Join(home, ".portside")
	create := func(name string) string {
		t.Helper()
		path := filepath.Join(home, name)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("private-contents"), 0600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	user := create(".npmrc")
	global := create("node/etc/npmrc")
	git := create("xdg/git/config")
	custom := create("custom path/.npmrc")
	link := filepath.Join(home, ".zshrc")
	if err := os.Symlink(custom, link); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(home, ".gitconfig"), 0700); err != nil {
		t.Fatal(err)
	}
	load := func() []DeveloperFile {
		t.Helper()
		files, err := DeveloperFiles(dir)
		if err != nil {
			t.Fatal(err)
		}
		b, err := json.Marshal(files)
		if err != nil || strings.Contains(string(b), "private-contents") {
			t.Fatal("invalid file metadata")
		}
		return slices.DeleteFunc(files, func(f DeveloperFile) bool { return !strings.HasPrefix(f.Path, home+"/") })
	}
	expected := func(path, tool string) DeveloperFile {
		t.Helper()
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		return DeveloperFile{Path: path, Tool: tool, Added: tool == "", Available: true, SizeBytes: new(info.Size()), ModifiedAt: new(info.ModTime().Unix())}
	}
	want := []DeveloperFile{expected(user, "npm"), expected(global, "npm global"), expected(git, "Git"), expected(link, "Zsh")}
	if got := load(); !reflect.DeepEqual(got, want) {
		t.Fatalf("defaults: %+v", got)
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatal("listing wrote preferences")
	}
	if err := EditFiles(dir, []string{custom, home}, true); err == nil {
		t.Fatal("accepted directory")
	}
	if got := load(); !reflect.DeepEqual(got, want) {
		t.Fatal("partially saved invalid batch")
	}
	other := create(".other")
	if err := EditFiles(dir, []string{custom, other, custom, user}, true); err != nil {
		t.Fatal(err)
	}
	added := []DeveloperFile{expected(custom, ""), expected(other, "")}
	if got := load(); !reflect.DeepEqual(got, slices.Concat(added, want)) {
		t.Fatalf("added: %+v", got)
	}
	if err := os.Remove(other); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(global); err != nil {
		t.Fatal(err)
	}
	if got := load(); got[1].Available || got[1].SizeBytes != nil || got[1].ModifiedAt != nil || len(got) != 5 {
		t.Fatalf("moved: %+v", got)
	}
	if err := EditFiles(dir, []string{custom, other}, false); err != nil {
		t.Fatal(err)
	}
	if err := EditFiles(dir, []string{user}, false); err == nil {
		t.Fatal("removed detected default")
	}
	if data, err := os.ReadFile(custom); err != nil || string(data) != "private-contents" {
		t.Fatal("file modified")
	}
	if got := load(); len(got) != 3 {
		t.Fatalf("removed: %+v", got)
	}
}

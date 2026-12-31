package project

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"lightkeeper/internal/model"
)

func TestPortPinIdentityAndStorage(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "prefs")
	target := model.Target{ID: "first", Root: model.Ptr("/dev/app"), CWD: model.Ptr("/dev/app/src"), Executable: "node"}
	key := ListenerPin(target, 5173)
	for range 2 {
		if err := PinPort(dir, key, true); err != nil {
			t.Fatal(err)
		}
	}
	target.ID, target.Executable = "next", "vite"
	if got, err := PortPins(dir); err != nil || !slices.Equal(got, []PortPin{ListenerPin(target, 5173)}) {
		t.Fatal(got, err)
	}
	if key == ListenerPin(target, 3000) {
		t.Fatal("pin leaked to another port")
	}
	target.Root = model.Ptr("/other/app")
	if key == ListenerPin(target, 5173) {
		t.Fatal("pin leaked across worktrees")
	}
	target.Root = nil
	local := ListenerPin(target, 5173)
	target.Executable = "python"
	if local == ListenerPin(target, 5173) {
		t.Fatal("different executable outside Git")
	}
	target.CWD = nil
	if PinPort(dir, ListenerPin(target, 5173), true) == nil {
		t.Fatal("accepted bare port")
	}
	if err := PinPort(dir, key, false); err != nil {
		t.Fatal(err)
	}
	if got, err := PortPins(dir); len(got) > 0 || err != nil {
		t.Fatal(got, err)
	}
	file := filepath.Join(dir, "port-pins.json")
	if err := os.WriteFile(file, []byte("not-json"), 0600); err != nil {
		t.Fatal(err)
	}
	if PinPort(dir, key, true) == nil {
		t.Fatal("overwrote damaged preferences")
	}
}

func TestFilePinsIndependentOfShortcuts(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	dir := filepath.Join(home, "prefs")
	added := filepath.Join(home, "notes")
	detected := filepath.Join(home, ".npmrc")
	if err := os.WriteFile(added, []byte("test"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(added, detected); err != nil {
		t.Fatal(err)
	}
	if err := EditFiles(dir, []string{added}, true); err != nil {
		t.Fatal(err)
	}
	check := func(path string, pin, custom bool) {
		t.Helper()
		files, err := DeveloperFiles(dir)
		if err != nil {
			t.Fatal(err)
		}
		for _, file := range files {
			if file.Path == path && file.Pinned == pin && file.Added == custom {
				return
			}
		}
		t.Fatalf("wrong file state for %s", path)
	}
	for _, p := range []string{added, detected} {
		if err := PinFile(dir, p, true); err != nil {
			t.Fatal(err)
		}
	}
	check(added, true, true)
	check(detected, true, false)
	if err := PinFile(dir, added, false); err != nil {
		t.Fatal(err)
	}
	check(added, false, true)
	check(detected, true, false)
	if err := PinFile(dir, filepath.Join(home, "absent"), true); err == nil {
		t.Fatal("accepted unlisted file")
	}
}

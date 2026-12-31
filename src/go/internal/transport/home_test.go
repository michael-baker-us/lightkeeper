package transport

import (
	"path/filepath"
	"testing"
)

func TestLightkeeperSharesExistingService(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("LIGHTKEEPER_HOME", "")
	t.Setenv("PORTSIDE_HOME", "")
	if got := SocketPath(Home()); got != filepath.Join(home, ".portside", "portside.sock") {
		t.Fatal(got)
	}
	t.Setenv("PORTSIDE_HOME", "/tmp/previous")
	if Home() != "/tmp/previous" {
		t.Fatal("lost legacy home override")
	}
	t.Setenv("LIGHTKEEPER_HOME", "/tmp/current")
	if Home() != "/tmp/current" {
		t.Fatal("expected Lightkeeper override to take priority")
	}
}

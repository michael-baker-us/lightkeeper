package project

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestMeasureFolder(t *testing.T) {
	dir, outside := t.TempDir(), t.TempDir()
	for _, path := range []string{".git/config", "node_modules/pkg/file", "empty"} {
		full := filepath.Join(dir, path)
		if err := os.MkdirAll(filepath.Dir(full), 0700); err != nil {
			t.Fatal(err)
		}
		data := []byte("abc")
		if path == "empty" {
			data = nil
		}
		if err := os.WriteFile(full, data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Link(filepath.Join(dir, ".git/config"), filepath.Join(dir, "hard")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(outside, "external"), []byte("outside"), 0600); err != nil {
		t.Fatal(err)
	}
	for path, target := range map[string]string{"external": outside, "loop": dir, "missing": "broken"} {
		if err := os.Symlink(target, filepath.Join(dir, path)); err != nil {
			t.Fatal(err)
		}
	}
	got, err := MeasureFolder(t.Context(), dir)
	if err != nil || got != (FolderSize{Files: 3, Bytes: 6}) {
		t.Fatal(got, err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := MeasureFolder(ctx, dir); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if _, err := MeasureFolder(t.Context(), filepath.Join(dir, "empty")); err == nil {
		t.Fatal("accepted file as folder")
	}
}

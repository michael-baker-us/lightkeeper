package project

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"syscall"
	"time"
)

type FolderSize struct {
	Bytes   int64 `json:"bytes"`
	Files   int   `json:"files"`
	Partial bool  `json:"partial"`
}

// MeasureFolder counts logical bytes, including ignored files, on explicit request.
// Never open file contents or follow links into other trees.
func MeasureFolder(parent context.Context, path string) (FolderSize, error) {
	var result FolderSize
	root, err := os.OpenRoot(path)
	if err != nil {
		return result, err
	}
	defer root.Close()
	ctx, cancel := context.WithTimeout(parent, 20*time.Second)
	defer cancel()
	linked := make(map[[2]uint64]bool)
	err = fs.WalkDir(root.FS(), ".", func(name string, entry fs.DirEntry, err error) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			if name == "." {
				return err
			}
			result.Partial = true
			return nil
		}
		if !entry.Type().IsRegular() {
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			result.Partial = true
			return nil
		}
		if !info.Mode().IsRegular() {
			return nil
		}
		if st, ok := info.Sys().(*syscall.Stat_t); ok && st.Nlink > 1 {
			id := [2]uint64{uint64(st.Dev), uint64(st.Ino)}
			if linked[id] {
				return nil
			}
			linked[id] = true
		}
		result.Bytes += info.Size()
		result.Files++
		return nil
	})
	if errors.Is(err, context.DeadlineExceeded) {
		result.Partial = true
		return result, nil
	}
	return result, err
}

// FormatSize uses decimal file units, distinct from process memory in MiB.
func FormatSize(bytes int64) string {
	if bytes < 1000 {
		return fmt.Sprintf("%d B", bytes)
	}
	value := float64(bytes)
	for _, unit := range []string{"KB", "MB", "GB", "TB", "PB", "EB"} {
		value /= 1000
		if value < 999.5 {
			if value < 10 {
				return fmt.Sprintf("%.1f %s", value, unit)
			}
			return fmt.Sprintf("%.0f %s", value, unit)
		}
	}
	return fmt.Sprintf("%d B", bytes)
}

func (s FolderSize) String() string {
	unit := "files"
	if s.Files == 1 {
		unit = "file"
	}
	label := fmt.Sprintf("%s · %d %s", FormatSize(s.Bytes), s.Files, unit)
	if s.Partial {
		label += " · partial"
	}
	return label
}

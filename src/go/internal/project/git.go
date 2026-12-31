// Package project resolves worktrees from metadata and reads status only on demand.
package project

import (
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
)

type entry struct {
	info  os.FileInfo
	label string
}

var mu sync.Mutex
var heads = map[string]entry{}

func read(path string) string {
	f, e := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if e != nil {
		return ""
	}
	defer f.Close()
	if s, e := f.Stat(); e != nil || !s.Mode().IsRegular() || s.Size() > 4096 {
		return ""
	}
	b, e := io.ReadAll(io.LimitReader(f, 4097))
	if e != nil || len(b) > 4096 {
		return ""
	}
	return strings.TrimSpace(string(b))
}
func head(path string) string {
	s, e := os.Lstat(path)
	if e != nil || !s.Mode().IsRegular() || dataless(s) {
		return ""
	}
	mu.Lock()
	defer mu.Unlock()
	if c, ok := heads[path]; ok && os.SameFile(s, c.info) && s.ModTime() == c.info.ModTime() && s.Size() == c.info.Size() {
		return c.label
	}
	h := read(path)
	label := ""
	if branch, ok := strings.CutPrefix(h, "ref: refs/heads/"); ok {
		label = branch
	} else if len(h) == 40 || len(h) == 64 {
		if _, e := hex.DecodeString(h); e == nil {
			label = "detached " + h[:8]
		}
	}
	if len(heads) >= 128 {
		clear(heads)
	}
	heads[path] = entry{s, label}
	return label
}
func Resolve(dir string) (string, string) {
	if !filepath.IsAbs(dir) {
		return "", ""
	}
	for dir = filepath.Clean(dir); dir != "/"; dir = filepath.Dir(dir) {
		path := filepath.Join(dir, ".git")
		st, e := os.Lstat(path)
		if os.IsNotExist(e) {
			continue
		}
		if e != nil || dataless(st) {
			return "", ""
		}
		if st.Mode().IsRegular() {
			ref, ok := strings.CutPrefix(read(path), "gitdir: ")
			if !ok {
				return "", ""
			}
			if !filepath.IsAbs(ref) {
				ref = filepath.Join(dir, ref)
			}
			path = filepath.Clean(ref)
		} else if !st.IsDir() {
			return "", ""
		}
		if label := head(filepath.Join(path, "HEAD")); label != "" {
			return dir, label
		}
		return "", ""
	}
	return "", ""
}

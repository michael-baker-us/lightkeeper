package service

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"syscall"
)

type Disk string
type envelope struct {
	Version  int
	Records  json.RawMessage
	Checksum string
}

func Private(path string, kind os.FileMode, perm os.FileMode) error {
	s, e := os.Lstat(path)
	if e != nil {
		return e
	}
	if s.Mode().Type() != kind || s.Mode().Perm() != perm || int(s.Sys().(*syscall.Stat_t).Uid) != os.Geteuid() {
		return fmt.Errorf("unsafe owner or permissions for %s", filepath.Base(path))
	}
	return nil
}
func (d Disk) path() string { return filepath.Join(string(d), "schedules.json") }
func (d Disk) Load() (Records, error) {
	if err := Private(d.path(), 0, 0600); os.IsNotExist(err) {
		return Records{}, nil
	} else if err != nil {
		return nil, err
	}
	f, err := os.OpenFile(d.path(), os.O_RDONLY|syscall.O_NOFOLLOW, 0)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, 1<<20+1))
	if err != nil {
		return nil, err
	}
	var env envelope
	var result Records
	if len(b) > 1<<20 || json.Unmarshal(b, &env) != nil || env.Version != 1 || env.Checksum != fmt.Sprintf("%x", sha256.Sum256(env.Records)) || json.Unmarshal(env.Records, &result) != nil || result == nil {
		return nil, fmt.Errorf("corrupt schedule file · move aside to reset safely")
	}
	for id, r := range result {
		if id == "" || r.Generation <= 0 || r.Fingerprint == "" || len(r.Endpoints) == 0 || (!r.Firing && (r.Schedule.Deadline == nil || r.Schedule.Mode != "lease" && r.Schedule.Mode != "curfew")) {
			return nil, fmt.Errorf("invalid schedule record")
		}
	}
	return result, nil
}
func (d Disk) Save(r Records) error {
	if err := Private(d.path(), 0, 0600); err != nil && !os.IsNotExist(err) {
		return err
	}
	b, err := json.Marshal(r)
	if err != nil {
		return err
	}
	env := envelope{1, b, fmt.Sprintf("%x", sha256.Sum256(b))}
	data, err := json.Marshal(env)
	if err != nil || len(data) > 1<<20 || !bytes.Contains(data, b) {
		return fmt.Errorf("invalid schedule data")
	}
	f, err := os.CreateTemp(string(d), ".schedule-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	defer f.Close()
	if _, err = f.Write(data); err != nil {
		return err
	}
	if err = f.Sync(); err != nil {
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	if err = os.Rename(f.Name(), d.path()); err != nil {
		return err
	}
	dir, err := os.Open(string(d))
	if err != nil {
		return err
	}
	defer dir.Close()
	if err = dir.Sync(); err == syscall.EINVAL {
		return nil
	}
	return err
}

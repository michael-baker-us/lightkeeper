// Package transport implements bounded JSON lines on an owner-only Unix socket.
package transport

import (
	"errors"
	"net"
	"os"
	"path/filepath"
	"syscall"
	"time"

	"golang.org/x/sys/unix"

	"lightkeeper/internal/service"
)

func Home() string {
	if dir := os.Getenv("LIGHTKEEPER_HOME"); dir != "" {
		return dir
	}
	// Keep existing clients and schedules on the same private socket.
	if dir := os.Getenv("PORTSIDE_HOME"); dir != "" {
		return dir
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".portside")
}

func SocketPath(dir string) string { return filepath.Join(dir, "portside.sock") }
func peer(c *net.UnixConn) bool {
	raw, e := c.SyscallConn()
	if e != nil {
		return false
	}
	ok := false
	err := raw.Control(func(fd uintptr) {
		cred, err := unix.GetsockoptXucred(int(fd), unix.SOL_LOCAL, unix.LOCAL_PEERCRED)
		ok = err == nil && int(cred.Uid) == os.Geteuid()
	})
	return err == nil && ok
}

type Listener struct {
	*net.UnixListener
	lock *os.File
}

var ErrLocked = errors.New("Lightkeeper lock unavailable")

func (l *Listener) Close() error { err := l.UnixListener.Close(); l.lock.Close(); return err }
func ValidateHome(dir string) error {
	if !filepath.IsAbs(dir) || len(SocketPath(dir)) >= 104 || os.Geteuid() == 0 {
		return errors.New("use a short, absolute per-user directory and run without root")
	}
	return nil
}

func Listen(dir string) (*Listener, error) {
	if err := ValidateHome(dir); err != nil {
		return nil, err
	}
	if e := os.Mkdir(dir, 0700); e != nil && !os.IsExist(e) {
		return nil, e
	}
	if e := service.Private(dir, os.ModeDir, 0700); e != nil {
		return nil, e
	}
	name := filepath.Join(dir, "lock")
	f, e := os.OpenFile(name, os.O_CREATE|os.O_RDWR|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0600)
	if e != nil {
		return nil, e
	}
	success := false
	defer func() {
		if !success {
			f.Close()
		}
	}()
	if err := service.Private(name, 0, 0600); err != nil {
		return nil, err
	}
	if err := unix.Flock(int(f.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
		if errors.Is(err, unix.EWOULDBLOCK) {
			return nil, ErrLocked
		}
		return nil, err
	}
	sock := SocketPath(dir)
	if e := service.Private(sock, os.ModeSocket, 0600); e == nil {
		c, err := net.DialTimeout("unix", sock, time.Second)
		if err == nil {
			c.Close()
			return nil, errors.New("service already listening")
		}
		if !errors.Is(err, syscall.ECONNREFUSED) {
			return nil, err
		}
		if err = os.Remove(sock); err != nil {
			return nil, err
		}
	} else if !os.IsNotExist(e) {
		return nil, e
	}
	l, err := net.ListenUnix("unix", &net.UnixAddr{Name: sock, Net: "unix"})
	if err != nil {
		return nil, err
	}
	if err = os.Chmod(sock, 0600); err != nil {
		l.Close()
		return nil, err
	}
	success = true
	return &Listener{l, f}, nil
}

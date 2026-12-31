package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"golang.org/x/sys/unix"

	"lightkeeper/internal/discovery"
	"lightkeeper/internal/model"
	"lightkeeper/internal/service"
	"lightkeeper/internal/transport"
)

// Use the normal permission checks and v1 list handshake. Never launch the
// service here: a newly started daemon could enforce retained schedules.
func doctor(ctx context.Context, out io.Writer) int {
	dir := transport.Home()
	status := 0
	failCheck := func(message string) {
		fmt.Fprintln(out, "✗", model.Clean(message))
		status = 1
	}
	fmt.Fprintln(out, "Lightkeeper ·", model.Clean(dir))
	if err := transport.ValidateHome(dir); err != nil {
		failCheck(err.Error())
		return status
	}
	var snapshot model.Snapshot
	var scheduled int
	if err := service.Private(dir, os.ModeDir, 0700); os.IsNotExist(err) {
		if unix.Access(filepath.Dir(dir), unix.W_OK|unix.X_OK) != nil {
			failCheck("Cannot create service directory · check parent directory permissions")
		} else {
			fmt.Fprintln(out, "· Service directory will be created on first live start")
		}
	} else if err != nil {
		failCheck("Expected a private directory owned by you (0700) · " + err.Error())
		return status
	} else {
		if err := service.Private(filepath.Join(dir, "lock"), 0, 0600); err != nil && !os.IsNotExist(err) {
			failCheck(err.Error())
		}
		records, err := service.Disk(dir).Load()
		if err != nil {
			failCheck("Schedule storage · " + err.Error())
		} else {
			scheduled = len(records)
			if unix.Access(dir, unix.W_OK|unix.X_OK) != nil {
				failCheck("Schedule directory is not writable")
			} else {
				fmt.Fprintf(out, "✓ Schedule storage permissions OK · %d saved\n", scheduled)
			}
		}
		err = service.Private(transport.SocketPath(dir), os.ModeSocket, 0600)
		if err == nil {
			s, fault := list()
			if fault != nil {
				failCheck("Service socket · " + fault.Message + " · check the running daemon and CLI versions")
			} else {
				fmt.Fprintln(out, "✓ Service running · private socket connected · protocol and snapshot v1")
				snapshot = s
			}
		} else if !os.IsNotExist(err) {
			failCheck("Service socket · " + err.Error())
		}
	}
	if snapshot.Schema == 0 {
		if scheduled > 0 {
			failCheck("Cannot verify scheduled stops · check the service before restarting")
		} else if status == 0 {
			fmt.Fprintln(out, "· Service idle · launch the live dashboard to start it")
		}
		s, err := discovery.Scan(ctx)
		if err != nil {
			failCheck("Process discovery · " + err.Error())
			return status
		}
		snapshot = s
	}
	if snapshot.Partial {
		failCheck("Process discovery incomplete · check macOS permissions and retry")
	} else {
		ports, _, _ := snapshot.Stats()
		fmt.Fprintf(out, "✓ Process discovery · %d ports\n", ports)
	}
	if status == 0 {
		fmt.Fprintln(out, "All available checks passed.")
	}
	return status
}

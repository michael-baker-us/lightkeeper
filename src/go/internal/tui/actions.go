package tui

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
)

// These commands don't change a listener or depend on a writable service.
// Keep completion separate from schedule receipts and their refresh cycle.
type actionResult string

func (m *state) quickAction(key string, row Row) tea.Cmd {
	if row.Group != nil {
		m.feedback("Select a port inside the group first")
		return nil
	}
	if row.ID == "" {
		return nil
	}
	if key != "y" {
		if m.sim != nil {
			m.feedback("Demo · opening real apps is disabled")
			return nil
		}
		if m.status == "STALE" {
			m.feedback("Wait for a fresh scan")
			return nil
		}
	}
	ctx := m.ctx
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
		defer cancel()
		switch key {
		case "o":
			url := row.WebURL(row.Port)
			if url == "" {
				return actionResult("No local web URL for this port")
			}
			if exec.CommandContext(ctx, "/usr/bin/open", url).Run() != nil {
				return actionResult("Could not open browser")
			}
			return actionResult("Opened " + url)
		case "f":
			path := row.Path()
			if !filepath.IsAbs(path) {
				return actionResult("Directory unavailable")
			}
			info, err := os.Stat(path)
			if err != nil || !info.IsDir() || exec.CommandContext(ctx, "/usr/bin/open", "-R", path).Run() != nil {
				return actionResult("Could not reveal directory in Finder")
			}
			return actionResult("Revealed in Finder")
		default:
			address := row.CopyAddress(row.Port)
			cmd := exec.CommandContext(ctx, "/usr/bin/pbcopy")
			cmd.Stdin = strings.NewReader(address)
			if address == "" || cmd.Run() != nil {
				return actionResult("Could not copy address")
			}
			return actionResult("Copied " + address)
		}
	}
}

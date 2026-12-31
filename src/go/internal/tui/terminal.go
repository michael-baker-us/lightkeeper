package tui

import (
	"bytes"
	"io"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/term"
)

// Bubble Tea erases the screen before delivering WindowSizeMsg to Update.
// Drop redundant notifications before they trigger a full repaint.
func skipUnchangedSize(model tea.Model, msg tea.Msg) tea.Msg {
	if size, ok := msg.(tea.WindowSizeMsg); ok {
		m := model.(*state)
		if size.Width == m.w && size.Height == m.h {
			return nil
		}
	}
	return msg
}

// Keep the terminal descriptor available for size and color detection.
type dashboardOutput struct{ term.File }

func (out dashboardOutput) Write(frame []byte) (int, error) {
	// Bubble Tea flushes each frame in one write. iTerm2 can archive the
	// entire previous dashboard on a home + ED 2, even in the alternate
	// buffer. Erase the first row and the rows below it separately, then
	// return home. Never erase the user's scrollback (ED 3).
	const clear = ansi.CursorHomePosition + ansi.EraseEntireScreen
	if !bytes.Contains(frame, []byte(clear)) {
		return out.File.Write(frame)
	}
	const reset = ansi.CursorHomePosition + ansi.EraseLineRight + "\x1b[B" +
		ansi.EraseScreenBelow + ansi.CursorHomePosition
	data := bytes.ReplaceAll(frame, []byte(clear), []byte(reset))
	// The window may have shrunk again while this repaint was in flight.
	// Cursor-down stops at the last row, whereas a line feed scrolls it.
	// Leave incremental frames alone: they can use LF to scroll a region.
	data = bytes.ReplaceAll(data, []byte("\n"), []byte("\x1b[B"))
	n, err := out.File.Write(data)
	if err != nil {
		return 0, err
	}
	if n != len(data) {
		return 0, io.ErrShortWrite
	}
	return len(frame), nil
}

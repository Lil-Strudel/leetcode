package tui

import (
	"errors"
	"os/exec"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/Lil-Strudel/leetcode/internal/problem"
)

const clipboardInterval = 400 * time.Millisecond

var errNoTitle = errors.New("that page had no title; copy from the numbered title down")

type clipboardMsg struct {
	owner *clipboard
	text  string
	err   error
}

type clipboard struct {
	last        string
	hasBaseline bool
	unavailable bool
}

func (c *clipboard) read(delay time.Duration) tea.Cmd {
	return tea.Tick(delay, func(time.Time) tea.Msg {
		text, err := exec.Command("wl-paste", "--no-newline", "--type", "text").Output()
		if _, exited := err.(*exec.ExitError); exited {
			return clipboardMsg{owner: c}
		}
		return clipboardMsg{owner: c, text: string(text), err: err}
	})
}

func (c *clipboard) receive(msg clipboardMsg) (copied string, next tea.Cmd) {
	if msg.owner != c {
		return "", nil
	}
	if msg.err != nil {
		c.unavailable = true
		return "", nil
	}
	// What was copied before the screen opened may belong to another problem.
	if c.hasBaseline && msg.text != c.last {
		copied = msg.text
	}
	c.last, c.hasBaseline = msg.text, true
	return copied, c.read(clipboardInterval)
}

func readCopied(text string) (*problem.Capture, problem.Piece, error) {
	copied := problem.NewCapture()
	piece, err := copied.Add(text)
	if piece == problem.PagePiece && copied.Number == 0 {
		return nil, piece, errNoTitle
	}
	return copied, piece, err
}

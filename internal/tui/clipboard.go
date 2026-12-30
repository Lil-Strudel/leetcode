package tui

import (
	"os/exec"
	"time"

	tea "charm.land/bubbletea/v2"
)

const clipboardInterval = 400 * time.Millisecond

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

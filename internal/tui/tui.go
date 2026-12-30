package tui

import (
	"context"
	"errors"
	"os/exec"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/Lil-Strudel/leetcode/internal/problem"
	"github.com/Lil-Strudel/leetcode/internal/report"
)

type screen interface {
	update(tea.Msg) (screen, tea.Cmd)
	lines(width, height int) []string
	help() string
}

type model struct {
	screen        screen
	width, height int
}

type Start int

const (
	StartAtList Start = iota
	StartAtCapture
	StartAtImport
)

func Run(ctx context.Context, root string, start Start) error {
	ctx, stopRuns := context.WithCancel(ctx)
	list, err := newList(ctx, root)
	if err != nil {
		stopRuns()
		return err
	}
	defer list.runs.Wait()
	defer stopRuns()
	var first screen = list
	switch start {
	case StartAtCapture:
		first = newCapture(list)
	case StartAtImport:
		first = newImport(list)
	}
	_, err = tea.NewProgram(model{screen: first}, tea.WithContext(ctx)).Run()
	if errors.Is(err, tea.ErrProgramKilled) && ctx.Err() != nil {
		return nil
	}
	return err
}

func (m model) Init() tea.Cmd {
	if starter, ok := m.screen.(interface{ start() tea.Cmd }); ok {
		return starter.start()
	}
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		return m, nil
	case tea.KeyPressMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
	}
	next, cmd := m.screen.update(msg)
	m.screen = next
	return m, cmd
}

func (m model) View() tea.View {
	bodyHeight := max(m.height-2, 1)
	lines := m.screen.lines(max(m.width, 20), bodyHeight)
	if len(lines) > bodyHeight {
		lines = lines[:bodyHeight]
	}
	for len(lines) < bodyHeight {
		lines = append(lines, "")
	}
	view := tea.NewView(strings.Join(append(lines, "", report.Dim.Render(m.screen.help())), "\n"))
	view.AltScreen = true
	view.WindowTitle = "lc"
	return view
}

func openInBrowser(p *problem.Problem) error {
	return exec.Command("xdg-open", p.URL()).Start()
}

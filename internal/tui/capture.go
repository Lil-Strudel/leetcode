package tui

import (
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/Lil-Strudel/leetcode/internal/problem"
	"github.com/Lil-Strudel/leetcode/internal/report"
)

type captureScreen struct {
	list          *listScreen
	capture       *problem.Capture
	clipboard     *clipboard
	notice        string
	noticeIsError bool
}

func newCapture(list *listScreen) *captureScreen {
	return &captureScreen{list: list, capture: problem.NewCapture(), clipboard: &clipboard{}}
}

func (s *captureScreen) start() tea.Cmd { return s.clipboard.read(0) }

func (s *captureScreen) update(msg tea.Msg) (screen, tea.Cmd) {
	switch msg := msg.(type) {
	case clipboardMsg:
		copied, next := s.clipboard.receive(msg)
		if copied != "" {
			s.add(copied)
		}
		return s, next
	case tea.PasteMsg:
		s.add(msg.Content)
	case tea.KeyPressMsg:
		return s.press(msg.String())
	}
	return s, nil
}

func (s *captureScreen) press(key string) (screen, tea.Cmd) {
	switch key {
	case "esc":
		return s.list.reload(), nil
	case "p":
		s.add(s.clipboard.last)
	case "tab":
		s.capture.Solved = !s.capture.Solved
	case "enter":
		p, err := s.capture.Save(s.list.root)
		if p == nil {
			s.notice, s.noticeIsError = err.Error(), true
			return s, nil
		}
		detail := newDetail(s.list, p)
		if err != nil {
			detail.notice = err.Error()
		}
		return detail, detail.start()
	}
	return s, nil
}

func (s *captureScreen) add(text string) {
	piece, err := s.capture.Add(text)
	switch {
	case err != nil:
		s.notice, s.noticeIsError = err.Error(), true
	case piece == problem.NoPiece:
		s.notice, s.noticeIsError = "Ignored something that isn't a problem page or code.", false
	default:
		s.notice, s.noticeIsError = "Got the "+string(piece)+".", false
	}
}

func (s *captureScreen) lines(width, height int) []string {
	c := s.capture
	title := "copy from the title down through the constraints"
	if c.Number != 0 {
		title = strings.TrimSpace(c.Title + "  " + c.Difficulty)
	}
	examples := "copied with the page"
	if len(c.Cases) > 0 {
		examples = plural(len(c.Cases), "case")
	}
	solved := "no"
	if c.Solved {
		solved = "yes"
	}
	instruction := "Copy each part in your browser. This screen is watching the clipboard."
	if s.clipboard.unavailable {
		instruction = "Copy each part in your browser and paste it here."
	}
	lines := []string{
		report.Strong.Render("Add a problem"), "", instruction, "",
		check(c.Number != 0, "Title", title),
		check(len(c.Cases) > 0, "Examples", examples),
		check(c.Sources[problem.TypeScript] != "", "TypeScript", "optional if you have Go"),
		check(c.Sources[problem.Go] != "", "Go", "optional if you have TypeScript"),
		"", "  Already solved: " + solved, "",
	}
	style := report.Dim
	if s.noticeIsError {
		style = report.Bad
	}
	return append(lines, style.Width(width).Render(s.notice))
}

func check(done bool, name, detail string) string {
	if done {
		return report.Good.Render("  ✓ ") + name + "  " + report.Dim.Render(detailWhenDone(name, detail))
	}
	return "  · " + name + "  " + report.Dim.Render(detail)
}

func detailWhenDone(name, detail string) string {
	if name == problem.TypeScript.Name() || name == problem.Go.Name() {
		return ""
	}
	return detail
}

func (s *captureScreen) help() string {
	return "enter save   tab toggle solved   p use current clipboard   esc cancel"
}

package tui

import (
	"fmt"
	"maps"
	"slices"

	tea "charm.land/bubbletea/v2"

	"github.com/Lil-Strudel/leetcode/internal/problem"
	"github.com/Lil-Strudel/leetcode/internal/report"
)

type captureScreen struct {
	list          *listScreen
	clipboard     *clipboard
	current       *problem.Capture
	wanted        []problem.Lang
	notice        string
	noticeIsError bool
}

func newCapture(list *listScreen) *captureScreen {
	return &captureScreen{list: list, clipboard: &clipboard{}}
}

func (s *captureScreen) start() tea.Cmd { return s.clipboard.read(0) }

func (s *captureScreen) update(msg tea.Msg) (screen, tea.Cmd) {
	switch msg := msg.(type) {
	case clipboardMsg:
		copied, next := s.clipboard.receive(msg)
		after, cmd := s.add(copied)
		return after, tea.Batch(next, cmd)
	case tea.PasteMsg:
		return s.add(msg.Content)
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
		return s.add(s.clipboard.last)
	case "t":
		return s.want(problem.TypeScript)
	case "g":
		return s.want(problem.Go)
	case "b":
		return s.want(problem.Langs...)
	}
	return s, nil
}

func (s *captureScreen) want(langs ...problem.Lang) (screen, tea.Cmd) {
	if s.current == nil {
		return s, nil
	}
	s.wanted = langs
	s.notice, s.noticeIsError = "", false
	return s.openWhenComplete()
}

func (s *captureScreen) add(text string) (screen, tea.Cmd) {
	if text == "" {
		return s, nil
	}
	copied, piece, err := readCopied(text)
	switch {
	case err != nil:
		s.fail(err.Error())
	case piece == problem.PagePiece || piece == problem.TitlePiece:
		s.current, s.wanted = copied, nil
		s.notice, s.noticeIsError = "", false
	case piece == problem.NoPiece:
		s.notice, s.noticeIsError = "Ignored something that isn't a problem page or code.", false
	case s.current == nil:
		s.fail("Copy the problem page first.")
	case piece == problem.LinkPiece:
		s.current.Slug = copied.Slug
	case piece == problem.SourcePiece:
		return s.addSources(copied.Sources)
	}
	return s, nil
}

func (s *captureScreen) addSources(sources map[problem.Lang]string) (screen, tea.Cmd) {
	maps.Copy(s.current.Sources, sources)
	s.notice, s.noticeIsError = "", false
	for lang := range sources {
		if len(s.wanted) > 0 && !slices.Contains(s.wanted, lang) {
			s.fail("That was " + lang.Name() + ". Switch the language in LeetCode's editor and copy again.")
		}
	}
	return s.openWhenComplete()
}

func (s *captureScreen) openWhenComplete() (screen, tea.Cmd) {
	if len(s.wanted) == 0 {
		return s, nil
	}
	chosen := *s.current
	chosen.Sources = map[problem.Lang]string{}
	for _, lang := range s.wanted {
		source, copied := s.current.Sources[lang]
		if !copied {
			return s, nil
		}
		chosen.Sources[lang] = source
	}
	p, err := chosen.Save(s.list.root)
	if p == nil {
		s.fail(err.Error())
		return s, nil
	}
	detail := newDetail(s.list, p)
	if err != nil {
		detail.notice = err.Error()
	}
	return detail, detail.start()
}

func (s *captureScreen) fail(notice string) { s.notice, s.noticeIsError = notice, true }

func (s *captureScreen) lines(width, height int) []string {
	lines := []string{report.Strong.Render("Add a problem"), ""}
	if s.current == nil {
		instruction := "Copy the whole problem page in your browser. This screen is watching the clipboard."
		if s.clipboard.unavailable {
			instruction = "Copy the whole problem page in your browser and paste it here."
		}
		lines = append(lines, instruction)
	} else {
		lines = append(lines, report.Strong.Render(fmt.Sprintf("%d. %s", s.current.Number, s.current.Title))+
			report.Dim.Render("  "+s.current.Difficulty+"  "+plural(len(s.current.Cases), "case")), "")
		lines = append(lines, s.languageLines()...)
	}
	style := report.Dim
	if s.noticeIsError {
		style = report.Bad
	}
	return append(lines, "", style.Width(width).Render(s.notice))
}

func (s *captureScreen) languageLines() []string {
	if len(s.wanted) == 0 {
		return []string{"Which language?", "", "  t  TypeScript", "  g  Go", "  b  both"}
	}
	instruction := "Now copy the starter code from LeetCode's editor."
	if s.clipboard.unavailable {
		instruction = "Now copy the starter code from LeetCode's editor and paste it here."
	}
	lines := []string{instruction, ""}
	for _, lang := range s.wanted {
		if s.current.Sources[lang] == "" {
			lines = append(lines, "  · "+lang.Name())
		} else {
			lines = append(lines, report.Good.Render("  ✓ ")+lang.Name())
		}
	}
	return lines
}

func (s *captureScreen) help() string {
	if s.current == nil {
		return "p use current clipboard   esc cancel"
	}
	return "t TypeScript   g Go   b both   p use current clipboard   esc cancel"
}

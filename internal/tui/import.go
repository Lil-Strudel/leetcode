package tui

import (
	"fmt"

	tea "charm.land/bubbletea/v2"

	"github.com/Lil-Strudel/leetcode/internal/problem"
	"github.com/Lil-Strudel/leetcode/internal/report"
	"github.com/Lil-Strudel/leetcode/internal/runner"
)

type importedMsg struct {
	owner  *importScreen
	entry  *importedSolution
	report runner.Report
}

type importedSolution struct {
	problem *problem.Problem
	lang    problem.Lang
	report  *runner.Report
}

type importScreen struct {
	list          *listScreen
	clipboard     *clipboard
	current       *problem.Capture
	imported      []*importedSolution
	notice        string
	noticeIsError bool
}

func newImport(list *listScreen) *importScreen {
	return &importScreen{list: list, clipboard: &clipboard{}}
}

func (s *importScreen) start() tea.Cmd { return s.clipboard.read(0) }

func (s *importScreen) update(msg tea.Msg) (screen, tea.Cmd) {
	switch msg := msg.(type) {
	case clipboardMsg:
		copied, next := s.clipboard.receive(msg)
		return s, tea.Batch(next, s.add(copied))
	case tea.PasteMsg:
		return s, s.add(msg.Content)
	case importedMsg:
		if msg.owner == s {
			msg.entry.report = &msg.report
		}
	case tea.KeyPressMsg:
		if msg.String() == "esc" {
			return s.list.reload(), nil
		}
	}
	return s, nil
}

func (s *importScreen) add(text string) tea.Cmd {
	if text == "" {
		return nil
	}
	copied := problem.NewCapture()
	piece, err := copied.Add(text)
	switch {
	case err != nil:
		s.fail(err.Error())
	case piece == problem.PagePiece || piece == problem.TitlePiece:
		if copied.Number == 0 {
			s.current = nil
			s.fail("That page had no title. Copy from the numbered title down.")
			return nil
		}
		s.current = copied
		s.notice, s.noticeIsError = "", false
	case piece == problem.SourcePiece:
		return s.save(copied)
	}
	return nil
}

func (s *importScreen) save(copied *problem.Capture) tea.Cmd {
	if s.current == nil {
		s.fail("Copy the problem page first, then the code.")
		return nil
	}
	s.current.Sources, s.current.Solved = copied.Sources, copied.Solved
	if s.current.BelongsElsewhere(s.list.root) {
		s.fail("Not saved: that code looks like a different problem. Copy its page first.")
		return nil
	}
	p, err := s.current.Save(s.list.root)
	if err != nil {
		s.fail(err.Error())
		return nil
	}
	s.notice, s.noticeIsError = "", false

	var runs []tea.Cmd
	for lang := range copied.Sources {
		entry := &importedSolution{problem: p, lang: lang}
		s.imported = append(s.imported, entry)
		runs = append(runs, func() tea.Msg {
			s.list.runs.Add(1)
			defer s.list.runs.Done()
			return importedMsg{s, entry, runner.Run(s.list.ctx, s.list.root, p, lang, runner.AutoTimeout)}
		})
	}
	return tea.Batch(runs...)
}

func (s *importScreen) fail(notice string) { s.notice, s.noticeIsError = notice, true }

func (s *importScreen) lines(width, height int) []string {
	instruction := "Copy a problem page, then each of its solutions. Each solution is saved as you copy it."
	if s.clipboard.unavailable {
		instruction = "Paste a problem page here, then each of its solutions."
	}
	current := report.Dim.Render("waiting for a problem page")
	if s.current != nil {
		current = report.Strong.Render(fmt.Sprintf("%d. %s", s.current.Number, s.current.Title)) +
			report.Dim.Render("  "+plural(len(s.current.Cases), "case")+", waiting for code or the next page")
	}
	style := report.Dim
	if s.noticeIsError {
		style = report.Bad
	}
	lines := []string{
		report.Strong.Render("Import solved problems"), "", instruction, "",
		current, style.Render(s.notice), "",
		report.Dim.Render(plural(len(s.imported), "solution") + " imported"),
	}
	rows := max(height-len(lines), 1)
	for i := len(s.imported) - 1; i >= max(len(s.imported)-rows, 0); i-- {
		lines = append(lines, s.imported[i].line())
	}
	return lines
}

func (i *importedSolution) line() string {
	name := fmt.Sprintf("  %d. %s  %s  ", i.problem.Number, i.problem.Title, i.lang.Name())
	if i.report == nil {
		return name + report.Warn.Render("running…")
	}
	return name + report.Summary(*i.report)
}

func (s *importScreen) help() string { return "esc done" }

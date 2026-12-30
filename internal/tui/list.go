package tui

import (
	"context"
	"fmt"
	"strings"
	"sync"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/Lil-Strudel/leetcode/internal/problem"
	"github.com/Lil-Strudel/leetcode/internal/report"
)

var selectedStyle = lipgloss.NewStyle().Reverse(true)

type listScreen struct {
	ctx       context.Context
	runs      sync.WaitGroup
	root      string
	all       []*problem.Problem
	filter    string
	filtering bool
	cursor    int
	err       error
}

func newList(ctx context.Context, root string) (*listScreen, error) {
	all, err := problem.LoadAll(root)
	return &listScreen{ctx: ctx, root: root, all: all}, err
}

func (s *listScreen) reload() *listScreen {
	all, err := problem.LoadAll(s.root)
	s.err = err
	if err == nil {
		s.all = all
	}
	s.clampCursor()
	return s
}

func (s *listScreen) visible() []*problem.Problem {
	var shown []*problem.Problem
	for _, p := range s.all {
		text := strings.ToLower(fmt.Sprintf("%d %s %s", p.Number, p.Title, p.Difficulty))
		if strings.Contains(text, strings.ToLower(s.filter)) {
			shown = append(shown, p)
		}
	}
	return shown
}

func (s *listScreen) clampCursor() {
	s.cursor = max(min(s.cursor, len(s.visible())-1), 0)
}

func (s *listScreen) update(msg tea.Msg) (screen, tea.Cmd) {
	key, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return s, nil
	}
	if s.filtering {
		return s.updateFilter(key)
	}
	switch key.String() {
	case "q":
		return s, tea.Quit
	case "j", "down":
		s.cursor++
	case "k", "up":
		s.cursor--
	case "g", "home":
		s.cursor = 0
	case "G", "end":
		s.cursor = len(s.all)
	case "/":
		s.filtering, s.filter = true, ""
	case "esc":
		s.filter = ""
	case "n":
		capture := newCapture(s)
		return capture, capture.start()
	case "i":
		batch := newImport(s)
		return batch, batch.start()
	case "enter", "l":
		return s.open()
	}
	s.clampCursor()
	return s, nil
}

func (s *listScreen) updateFilter(key tea.KeyPressMsg) (screen, tea.Cmd) {
	switch key.String() {
	case "enter":
		s.filtering = false
	case "esc":
		s.filtering, s.filter = false, ""
	case "backspace":
		if runes := []rune(s.filter); len(runes) > 0 {
			s.filter = string(runes[:len(runes)-1])
		}
	default:
		s.filter += key.Text
	}
	s.clampCursor()
	return s, nil
}

func (s *listScreen) open() (screen, tea.Cmd) {
	shown := s.visible()
	if len(shown) == 0 {
		return s, nil
	}
	detail := newDetail(s, shown[s.cursor])
	return detail, detail.start()
}

func (s *listScreen) lines(width, height int) []string {
	lines := []string{s.totals(), ""}
	if s.err != nil {
		lines = append(lines, report.Bad.Render(s.err.Error()), "")
	}
	if s.filtering || s.filter != "" {
		lines = append(lines, "/"+s.filter, "")
	}
	shown := s.visible()
	if len(s.all) == 0 {
		return append(lines, "No problems yet. Press n to add one.")
	}
	if len(shown) == 0 {
		return append(lines, "Nothing matches.")
	}

	titleWidth := max(min(width-42, 60), 10)
	lines = append(lines, report.Dim.Render(fmt.Sprintf("%5s  %-*s  %-10s  %-2s  %-2s  %s", "#", titleWidth, "Title", "Difficulty", "TS", "Go", "Solved on")))
	rows := max(height-len(lines), 1)
	first := max(s.cursor-rows+1, 0)
	for i := first; i < min(first+rows, len(shown)); i++ {
		lines = append(lines, row(shown[i], titleWidth, i == s.cursor))
	}
	return lines
}

func row(p *problem.Problem, titleWidth int, selected bool) string {
	title := lipgloss.NewStyle().Width(titleWidth).MaxWidth(titleWidth).MaxHeight(1).Render(p.Title)
	left := fmt.Sprintf("%5d  %s", p.Number, title)
	if selected {
		left = selectedStyle.Render(left)
	}
	return left + "  " + difficulty(p, 10) + "  " + mark(p, problem.TypeScript) + "   " + mark(p, problem.Go) + "   " + report.Dim.Render(p.LastSolvedOn())
}

func difficulty(p *problem.Problem, width int) string {
	style := lipgloss.NewStyle()
	switch p.Difficulty {
	case "Easy":
		style = report.Good
	case "Medium":
		style = report.Warn
	case "Hard":
		style = report.Bad
	}
	return style.Render(fmt.Sprintf("%-*s", width, p.Difficulty))
}

func mark(p *problem.Problem, lang problem.Lang) string {
	switch {
	case p.Solved(lang):
		return report.Good.Render("✓")
	case p.Solutions[lang] != nil:
		return report.Warn.Render("…")
	default:
		return report.Dim.Render("·")
	}
}

func (s *listScreen) totals() string {
	solved := 0
	perLang := map[problem.Lang]int{}
	perDifficulty := map[string]int{}
	for _, p := range s.all {
		for _, lang := range problem.Langs {
			if p.Solved(lang) {
				perLang[lang]++
			}
		}
		if p.Solved(problem.TypeScript) || p.Solved(problem.Go) {
			solved++
			perDifficulty[p.Difficulty]++
		}
	}
	return report.Strong.Render(fmt.Sprintf("%d solved", solved)) +
		fmt.Sprintf("   TypeScript %d   Go %d   ", perLang[problem.TypeScript], perLang[problem.Go]) +
		report.Good.Render(fmt.Sprintf("Easy %d", perDifficulty["Easy"])) + "   " +
		report.Warn.Render(fmt.Sprintf("Medium %d", perDifficulty["Medium"])) + "   " +
		report.Bad.Render(fmt.Sprintf("Hard %d", perDifficulty["Hard"]))
}

func (s *listScreen) help() string {
	if s.filtering {
		return "type to filter   enter keep   esc clear"
	}
	return "enter open   n new   i import   / filter   q quit"
}

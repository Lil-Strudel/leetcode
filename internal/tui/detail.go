package tui

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/Lil-Strudel/leetcode/internal/problem"
	"github.com/Lil-Strudel/leetcode/internal/report"
	"github.com/Lil-Strudel/leetcode/internal/runner"
)

const watchInterval = 200 * time.Millisecond

type watchMsg struct{ owner *detailScreen }

type reportMsg struct {
	owner  *detailScreen
	run    int
	report runner.Report
}

type noticeMsg struct {
	owner *detailScreen
	text  string
}

type langState struct {
	run     int
	running bool
	stale   bool
	cancel  context.CancelFunc
	report  *runner.Report
}

type fileStamp struct {
	modified time.Time
	size     int64
}

type detailScreen struct {
	list          *listScreen
	problem       *problem.Problem
	states        map[problem.Lang]*langState
	stamps        map[string]fileStamp
	showStatement bool
	scroll        int
	notice        string
}

func newDetail(list *listScreen, p *problem.Problem) *detailScreen {
	s := &detailScreen{list: list, problem: p, states: map[problem.Lang]*langState{}}
	for _, lang := range problem.Langs {
		s.states[lang] = &langState{}
	}
	s.stamps = s.readStamps()
	return s
}

func (s *detailScreen) start() tea.Cmd {
	return tea.Batch(s.watch(), s.runOrMarkStale(problem.Langs...))
}

func (s *detailScreen) watch() tea.Cmd {
	return tea.Tick(watchInterval, func(time.Time) tea.Msg { return watchMsg{s} })
}

func (s *detailScreen) readStamps() map[string]fileStamp {
	stamps := map[string]fileStamp{}
	for _, name := range []string{"solution.ts", "solution.go", "cases.txt", "problem.json"} {
		if info, err := os.Stat(s.problem.Path(name)); err == nil {
			stamps[name] = fileStamp{info.ModTime(), info.Size()}
		}
	}
	return stamps
}

func (s *detailScreen) runOrMarkStale(langs ...problem.Lang) tea.Cmd {
	if !s.problem.Manual {
		return s.run(runner.AutoTimeout, langs...)
	}
	for _, lang := range langs {
		s.states[lang].stale = true
	}
	return nil
}

func (s *detailScreen) run(timeout time.Duration, langs ...problem.Lang) tea.Cmd {
	var commands []tea.Cmd
	for _, lang := range langs {
		if s.problem.Solutions[lang] == nil {
			continue
		}
		state := s.states[lang]
		state.stop()
		ctx, cancel := context.WithCancel(s.list.ctx)
		state.run++
		state.running, state.stale, state.cancel = true, false, cancel
		run, target := state.run, *s.problem
		commands = append(commands, func() tea.Msg {
			s.list.runs.Add(1)
			defer s.list.runs.Done()
			return reportMsg{s, run, runner.Run(ctx, s.list.root, &target, lang, timeout)}
		})
	}
	return tea.Batch(commands...)
}

func (l *langState) stop() {
	if l.cancel != nil {
		l.cancel()
	}
	l.running = false
}

func (s *detailScreen) update(msg tea.Msg) (screen, tea.Cmd) {
	switch msg := msg.(type) {
	case watchMsg:
		if msg.owner != s {
			return s, nil
		}
		return s, tea.Batch(s.watch(), s.reactToSaves())
	case reportMsg:
		if msg.owner != s {
			return s, nil
		}
		if state := s.states[msg.report.Lang]; state.run == msg.run {
			state.stop()
			state.report = &msg.report
		}
	case noticeMsg:
		if msg.owner == s {
			s.notice = msg.text
		}
	case tea.KeyPressMsg:
		s.notice = ""
		return s.press(msg.String())
	}
	return s, nil
}

func (s *detailScreen) reactToSaves() tea.Cmd {
	before := s.stamps
	s.stamps = s.readStamps()
	changed := func(name string) bool { return before[name] != s.stamps[name] }

	if changed("problem.json") {
		if p, err := problem.Load(s.problem.Dir); err == nil {
			s.problem = p
		} else {
			s.notice = err.Error()
		}
	}
	var langs []problem.Lang
	for _, lang := range problem.Langs {
		if changed(lang.FileName()) || changed("cases.txt") {
			langs = append(langs, lang)
		}
	}
	return s.runOrMarkStale(langs...)
}

func (s *detailScreen) press(key string) (screen, tea.Cmd) {
	switch key {
	case "esc", "q", "h":
		for _, state := range s.states {
			state.stop()
		}
		return s.list.reload(), nil
	case "j", "down":
		s.scroll++
	case "k", "up":
		s.scroll = max(s.scroll-1, 0)
	case "tab":
		s.showStatement, s.scroll = !s.showStatement, 0
	case "r":
		timeout := runner.AutoTimeout
		if s.problem.Manual {
			timeout = runner.NoTimeout
		}
		return s, s.run(timeout, problem.Langs...)
	case "x":
		for _, state := range s.states {
			state.stop()
			state.run++
		}
	case "m":
		s.problem.Manual = !s.problem.Manual
		s.save()
	case "u":
		s.problem.Compare = s.problem.Compare.Next()
		s.save()
		return s, s.runOrMarkStale(problem.Langs...)
	case "s":
		s.toggleSolved(problem.TypeScript)
	case "S":
		s.toggleSolved(problem.Go)
	case "y":
		return s, s.copySource(problem.TypeScript)
	case "Y":
		return s, s.copySource(problem.Go)
	case "o":
		if err := openInBrowser(s.problem); err != nil {
			s.notice = err.Error()
		}
	case "e":
		return s, s.edit()
	}
	return s, nil
}

func (s *detailScreen) save() {
	if err := s.problem.Save(); err != nil {
		s.notice = err.Error()
	}
	s.stamps["problem.json"] = s.readStamps()["problem.json"]
}

func (s *detailScreen) toggleSolved(lang problem.Lang) {
	if s.problem.Solutions[lang] == nil {
		s.notice = "There is no " + lang.Name() + " solution yet."
		return
	}
	s.problem.ToggleSolved(lang)
	s.save()
}

func (s *detailScreen) copySource(lang problem.Lang) tea.Cmd {
	source, err := s.problem.PasteableSource(lang)
	if err != nil {
		s.notice = "There is no " + lang.Name() + " solution yet."
		return nil
	}
	copied := noticeMsg{s, "Copied the " + lang.Name() + " solution."}
	if _, err := exec.LookPath("wl-copy"); err != nil {
		return tea.Sequence(tea.SetClipboard(source), func() tea.Msg { return copied })
	}
	return func() tea.Msg {
		cmd := exec.Command("wl-copy")
		cmd.Stdin = strings.NewReader(source)
		if err := cmd.Run(); err != nil {
			return noticeMsg{s, "wl-copy: " + err.Error()}
		}
		return copied
	}
}

func (s *detailScreen) edit() tea.Cmd {
	editor := os.Getenv("EDITOR")
	if editor == "" {
		editor = "nvim"
	}
	command := strings.Fields(editor)
	for _, lang := range problem.Langs {
		if s.problem.Solutions[lang] != nil {
			command = append(command, lang.FileName())
		}
	}
	command = append(command, "cases.txt")

	done := func(err error) tea.Msg {
		if err != nil {
			return noticeMsg{s, "The editor failed: " + err.Error()}
		}
		return nil
	}
	if os.Getenv("TMUX") != "" {
		split := append([]string{"split-window", "-h", "-b", "-l", "60%", "-t", os.Getenv("TMUX_PANE"), "-c", s.problem.Dir}, command...)
		return func() tea.Msg { return done(exec.Command("tmux", split...).Run()) }
	}
	cmd := exec.Command(command[0], command[1:]...)
	cmd.Dir = s.problem.Dir
	return tea.ExecProcess(cmd, done)
}

func (s *detailScreen) lines(width, height int) []string {
	p := s.problem
	header := report.Strong.Render(fmt.Sprintf("%d. %s", p.Number, p.Title)) + "  " + difficulty(p, 0)
	settings := "runs on save"
	if p.Manual {
		settings = "manual: press r to run"
	}
	settings += "   compare: " + string(p.Compare)
	for _, lang := range problem.Langs {
		if p.Solutions[lang] != nil {
			settings += "   " + lang.Name() + " " + mark(p, lang)
		}
	}
	top := []string{header, report.Dim.Render(settings), report.Warn.Render(s.notice)}

	body := s.resultLines()
	if s.showStatement {
		body = s.statementLines()
	}
	body = strings.Split(lipgloss.NewStyle().Width(width).Render(strings.Join(body, "\n")), "\n")
	s.scroll = max(min(s.scroll, len(body)-(height-len(top))), 0)
	return append(top, body[s.scroll:]...)
}

func (s *detailScreen) statementLines() []string {
	statement := s.problem.Statement()
	if statement == "" {
		return []string{"No statement saved on this machine. Press o to open it on LeetCode."}
	}
	return strings.Split(statement, "\n")
}

func (s *detailScreen) resultLines() []string {
	var lines []string
	for _, lang := range problem.Langs {
		if s.problem.Solutions[lang] == nil {
			continue
		}
		state := s.states[lang]
		name := report.Strong.Render(lang.Name())
		switch {
		case state.running:
			lines = append(lines, name+"  "+report.Warn.Render("running…"))
		case state.report == nil:
			lines = append(lines, name+"  "+report.Dim.Render("not run yet"))
		case state.stale:
			lines = append(lines, report.Warn.Render("Out of date, press r"))
			lines = append(lines, report.Lines(*state.report)...)
		default:
			lines = append(lines, report.Lines(*state.report)...)
		}
		lines = append(lines, "")
	}
	return lines
}

func (s *detailScreen) help() string {
	return "e edit  r run  x stop  tab statement  m manual  u compare  y/Y copy ts/go  s/S solved ts/go  o open  esc back"
}

func plural(count int, noun string) string {
	if count == 1 {
		return "1 " + noun
	}
	return fmt.Sprintf("%d %ss", count, noun)
}

package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/Lil-Strudel/leetcode/internal/problem"
)

const (
	tsStub = "function first(n: number): number {\n    \n};"
	goStub = "func first(n int) int {\n    \n}"
)

func TestAddingAProblemInTheChosenLanguages(t *testing.T) {
	for _, test := range []struct {
		name   string
		key    rune
		before []string
		after  []string
		want   []problem.Lang
	}{
		{"typescript", 't', nil, []string{tsStub}, []problem.Lang{problem.TypeScript}},
		{"go", 'g', nil, []string{goStub}, []problem.Lang{problem.Go}},
		{"both", 'b', nil, []string{goStub, tsStub}, problem.Langs},
		{"code copied before choosing", 'g', []string{goStub}, nil, []problem.Lang{problem.Go}},
		{"code in a language that wasn't chosen", 'g', []string{tsStub}, []string{tsStub, goStub}, []problem.Lang{problem.Go}},
	} {
		t.Run(test.name, func(t *testing.T) {
			var current screen = newCapture(emptyList(t))
			paste := func(text string) {
				if _, ok := current.(*captureScreen); !ok {
					t.Fatal("opened the problem too early")
				}
				current, _ = current.update(tea.PasteMsg{Content: text})
			}
			paste(page("1. First"))
			for _, text := range test.before {
				paste(text)
			}
			if shown := strings.Join(current.lines(80, 24), "\n"); !strings.Contains(shown, "Which language?") {
				t.Fatalf("no language question:\n%s", shown)
			}
			current, _ = current.update(tea.KeyPressMsg{Code: test.key, Text: string(test.key)})
			for _, text := range test.after {
				paste(text)
			}

			detail, ok := current.(*detailScreen)
			if !ok {
				t.Fatalf("still on %T:\n%s", current, strings.Join(current.lines(80, 24), "\n"))
			}
			if len(detail.problem.Solutions) != len(test.want) {
				t.Fatalf("%+v", detail.problem.Solutions)
			}
			for _, lang := range test.want {
				if detail.problem.Solutions[lang] == nil || detail.problem.Solved(lang) {
					t.Errorf("%s: %+v", lang.Name(), detail.problem.Solutions[lang])
				}
			}
			if cases, err := detail.problem.Cases(); err != nil || len(cases) != 1 {
				t.Errorf("%v %+v", err, cases)
			}
		})
	}
}

func TestANewPageStartsOver(t *testing.T) {
	s := newCapture(emptyList(t))
	s.add(tsStub)
	if !strings.Contains(s.notice, "page first") {
		t.Fatalf("code without a page: %q", s.notice)
	}
	s.add(page("1. First"))
	s.add(tsStub)
	s.want(problem.Langs...)
	s.add(page("2. Second"))
	if s.current.Number != 2 || len(s.current.Sources) != 0 || len(s.wanted) != 0 {
		t.Fatalf("%+v %v", s.current, s.wanted)
	}
}

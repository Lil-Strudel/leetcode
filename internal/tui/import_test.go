package tui

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Lil-Strudel/leetcode/internal/problem"
)

func page(title string) string {
	return title + "\nEasy\n\nExample 1:\n\nInput: n = 1\nOutput: 1\n"
}

func emptyList(t *testing.T) *listScreen {
	t.Helper()
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "problems"), 0o755); err != nil {
		t.Fatal(err)
	}
	list, err := newList(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	return list
}

func TestImportingSeveralProblemsInARow(t *testing.T) {
	list := emptyList(t)
	root := list.root
	s := newImport(list)
	copyText := func(text string) { s.update(clipboardMsg{owner: s.clipboard, text: text}) }

	copyText(page("9. Copied Before Opening"))
	copyText("function early(n: number) {\n    return n\n}")
	if !strings.Contains(s.notice, "page first") {
		t.Fatalf("code without a page: %q", s.notice)
	}
	copyText(page("1. First"))
	copyText("function first(n: number) {\n    return n\n}")
	copyText("some unrelated text")
	copyText("func first(n int) int {\n    return n\n}")
	copyText(page("2. Second"))
	copyText("function second(n: number) {\n    return n\n}")
	copyText("func forgotToCopyThePage(n int) int {\n    return n\n}")
	if !strings.Contains(s.notice, "different problem") {
		t.Fatalf("code from another problem: %q", s.notice)
	}

	all, err := problem.LoadAll(root)
	if err != nil || len(all) != 2 || len(s.imported) != 3 {
		t.Fatalf("%v %+v", err, all)
	}
	if !all[0].Solved(problem.Go) || !all[0].Solved(problem.TypeScript) || !all[1].Solved(problem.TypeScript) || all[1].Solutions[problem.Go] != nil {
		t.Fatalf("%+v %+v", all[0].Solutions, all[1].Solutions)
	}
	if cases, err := all[1].Cases(); err != nil || len(cases) != 1 {
		t.Fatalf("%v %+v", err, cases)
	}
}

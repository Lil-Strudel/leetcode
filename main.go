package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"charm.land/lipgloss/v2"

	"github.com/Lil-Strudel/leetcode/internal/problem"
	"github.com/Lil-Strudel/leetcode/internal/report"
	"github.com/Lil-Strudel/leetcode/internal/runner"
	"github.com/Lil-Strudel/leetcode/internal/tui"
)

const usage = `lc              browse your problems
lc new          add a problem by copying its page, then picking TypeScript, Go or both
lc import       add many solved problems in a row, just by copying
lc run <which>  run one problem's cases, by number or slug`

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "lc:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	root, err := findRoot()
	if err != nil {
		return err
	}
	// Solutions run in their own process group, so the terminal's signals reach only lc.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer stop()
	switch {
	case len(args) == 0:
		return tui.Run(ctx, root, tui.StartAtList)
	case len(args) == 1 && args[0] == "new":
		return tui.Run(ctx, root, tui.StartAtCapture)
	case len(args) == 1 && args[0] == "import":
		return tui.Run(ctx, root, tui.StartAtImport)
	case len(args) == 2 && args[0] == "run":
		return runOnce(ctx, root, args[1])
	default:
		fmt.Println(usage)
		return nil
	}
}

func findRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for ; dir != filepath.Dir(dir); dir = filepath.Dir(dir) {
		if isRoot(dir) {
			return dir, nil
		}
	}
	executable, err := os.Executable()
	if err != nil {
		return "", err
	}
	if dir := filepath.Dir(executable); isRoot(dir) {
		return dir, nil
	}
	return "", errors.New("can't find the leetcode repo; run lc from inside it")
}

func isRoot(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, "harness", "run.mjs"))
	return err == nil
}

func runOnce(ctx context.Context, root, query string) error {
	p, err := problem.Find(root, query)
	if err != nil {
		return err
	}
	allOK := true
	for _, lang := range problem.Langs {
		if p.Solutions[lang] == nil {
			continue
		}
		result := runner.Run(ctx, root, p, lang, runner.NoTimeout)
		allOK = allOK && result.OK()
		for _, line := range report.Lines(result) {
			lipgloss.Println(line)
		}
	}
	if !allOK {
		return errors.New("some cases failed")
	}
	return nil
}

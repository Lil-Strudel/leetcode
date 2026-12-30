package runner

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"

	"github.com/Lil-Strudel/leetcode/harness"
	"github.com/Lil-Strudel/leetcode/internal/cases"
	"github.com/Lil-Strudel/leetcode/internal/judge"
	"github.com/Lil-Strudel/leetcode/internal/problem"
)

const (
	AutoTimeout = 10 * time.Second
	NoTimeout   = time.Duration(0)
)

type Verdict int

const (
	Failed Verdict = iota
	Passed
	NotJudged
)

type CaseReport struct {
	harness.Result
	cases.Case
	Verdict Verdict
}

type Report struct {
	Lang      problem.Lang
	Cases     []CaseReport
	Total     int
	RawOutput string
	Err       error
	TimedOut  bool
	Elapsed   time.Duration
}

func (r Report) Passed() int {
	count := 0
	for _, c := range r.Cases {
		if c.Verdict == Passed {
			count++
		}
	}
	return count
}

func (r Report) OK() bool {
	if r.Err != nil || len(r.Cases) != r.Total || r.Total == 0 {
		return false
	}
	for _, c := range r.Cases {
		if c.Verdict == Failed {
			return false
		}
	}
	return true
}

func Run(ctx context.Context, root string, p *problem.Problem, lang problem.Lang, timeout time.Duration) Report {
	report := Report{Lang: lang}
	all, err := p.Cases()
	if err != nil {
		report.Err = err
		return report
	}
	report.Total = len(all)
	if len(all) == 0 {
		return report
	}

	results, err := os.CreateTemp("", "lc-results-*")
	if err != nil {
		report.Err = err
		return report
	}
	results.Close()
	defer os.Remove(results.Name())

	runCtx := ctx
	if timeout > 0 {
		var cancel context.CancelFunc
		runCtx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}
	cmd, err := command(runCtx, root, p, lang, all)
	if err != nil {
		report.Err = err
		return report
	}
	cmd.Dir = root
	cmd.Env = append(os.Environ(), harness.ResultsEnv+"="+results.Name(), "NO_COLOR=1")
	killWholeGroup(cmd)

	var output bytes.Buffer
	cmd.Stdout, cmd.Stderr = &output, &output
	start := time.Now()
	exitErr := cmd.Run()
	report.Elapsed = time.Since(start)
	report.TimedOut = errors.Is(runCtx.Err(), context.DeadlineExceeded) && ctx.Err() == nil

	report.Cases, report.Err = readResults(results.Name(), all, p.Compare)
	stoppedEarly := len(report.Cases) < report.Total
	if report.Err == nil && !report.TimedOut && exitErr != nil && (stoppedEarly || report.OK()) {
		report.Err = exitErr
		report.RawOutput = output.String()
	}
	return report
}

func command(ctx context.Context, root string, p *problem.Problem, lang problem.Lang, all []cases.Case) (*exec.Cmd, error) {
	if lang == problem.Go {
		dir, err := filepath.Rel(root, p.Dir)
		if err != nil {
			return nil, err
		}
		return exec.CommandContext(ctx, "go", "test", "-count=1", "-vet=off", "-timeout=0", "./"+dir), nil
	}
	args := make([][]string, len(all))
	for i, c := range all {
		args[i] = c.Args
	}
	input, err := json.Marshal(args)
	if err != nil {
		return nil, err
	}
	cmd := exec.CommandContext(ctx, "node", "--no-warnings", filepath.Join(root, "harness", "run.mjs"),
		p.Path(lang.FileName()), p.Solutions[lang].Entry, p.Solutions[lang].Then)
	cmd.Stdin = bytes.NewReader(input)
	return cmd, nil
}

// go test runs the solution in a child process, which would outlive a kill aimed at go alone.
func killWholeGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.WaitDelay = time.Second
}

func readResults(path string, all []cases.Case, mode judge.Mode) ([]CaseReport, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	decoder := json.NewDecoder(file)
	var reports []CaseReport
	for _, c := range all {
		report := CaseReport{Case: c}
		if decoder.Decode(&report.Result) != nil {
			break
		}
		switch {
		case report.Error != "":
			report.Verdict = Failed
		case len(c.Want) == 0:
			report.Verdict = NotJudged
		case judge.Accepts(report.Got, c.Want, mode):
			report.Verdict = Passed
		}
		reports = append(reports, report)
	}
	return reports, nil
}

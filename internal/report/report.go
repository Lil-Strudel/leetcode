package report

import (
	"fmt"
	"strings"
	"time"

	"charm.land/lipgloss/v2"

	"github.com/Lil-Strudel/leetcode/internal/runner"
)

const (
	maxValueWidth = 400
	maxRawLines   = 40
)

var (
	Good   = lipgloss.NewStyle().Foreground(lipgloss.Green)
	Bad    = lipgloss.NewStyle().Foreground(lipgloss.Red)
	Warn   = lipgloss.NewStyle().Foreground(lipgloss.Yellow)
	Dim    = lipgloss.NewStyle().Faint(true)
	Strong = lipgloss.NewStyle().Bold(true)
)

func Lines(r runner.Report) []string {
	lines := []string{Strong.Render(r.Lang.Name()) + "  " + Summary(r)}
	for i, c := range r.Cases {
		lines = append(lines, caseLines(i+1, c)...)
	}
	if r.TimedOut {
		lines = append(lines, Bad.Render(fmt.Sprintf("  ✗ case %d was still running when time ran out", len(r.Cases)+1)))
	}
	if r.Err != nil && r.RawOutput == "" {
		lines = append(lines, "  "+Bad.Render(r.Err.Error()))
	}
	return append(lines, rawLines(r.RawOutput)...)
}

func Summary(r runner.Report) string {
	elapsed := Dim.Render("  " + r.Elapsed.Round(time.Millisecond).String())
	switch {
	case r.TimedOut:
		return Bad.Render("timed out") + elapsed
	case r.Err != nil:
		return Bad.Render("didn't finish") + elapsed
	case r.Total == 0:
		return Warn.Render("no cases in cases.txt")
	case r.OK():
		return Good.Render(fmt.Sprintf("%d/%d passed", r.Passed(), r.Total)) + elapsed
	default:
		return Bad.Render(fmt.Sprintf("%d/%d passed", r.Passed(), r.Total)) + elapsed
	}
}

func caseLines(number int, c runner.CaseReport) []string {
	elapsed := Dim.Render("  " + time.Duration(c.Nanos).Round(time.Microsecond).String())
	var lines []string
	switch c.Verdict {
	case runner.Passed:
		lines = []string{Good.Render(fmt.Sprintf("  ✓ case %d", number)) + elapsed}
	case runner.NotJudged:
		lines = []string{
			Warn.Render(fmt.Sprintf("  ? case %d has no expected value", number)) + elapsed,
			field("got", c.Got),
		}
	default:
		lines = []string{Bad.Render(fmt.Sprintf("  ✗ case %d", number)) + elapsed}
		for _, arg := range c.Args {
			lines = append(lines, field("input", arg))
		}
		for _, want := range c.Want {
			lines = append(lines, field("want", want))
		}
		if c.Error == "" {
			lines = append(lines, field("got", c.Got))
		}
		for _, line := range splitLines(c.Error) {
			lines = append(lines, "      "+Bad.Render(line))
		}
	}
	for _, line := range splitLines(c.Output) {
		lines = append(lines, "      "+Dim.Render("│ ")+line)
	}
	return lines
}

func field(name, value string) string {
	if runes := []rune(value); len(runes) > maxValueWidth {
		value = string(runes[:maxValueWidth]) + "…"
	}
	return "      " + Dim.Render(fmt.Sprintf("%-6s", name)) + value
}

func rawLines(output string) []string {
	lines := splitLines(output)
	if len(lines) > maxRawLines {
		lines = append(lines[:maxRawLines], Dim.Render("… more output hidden"))
	}
	for i := range lines {
		lines[i] = "  " + lines[i]
	}
	return lines
}

func splitLines(text string) []string {
	text = strings.TrimRight(strings.ReplaceAll(text, "\t", "    "), "\n")
	if text == "" {
		return nil
	}
	return strings.Split(text, "\n")
}

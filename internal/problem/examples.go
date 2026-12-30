package problem

import (
	"encoding/json"
	"regexp"
	"strings"

	"github.com/Lil-Strudel/leetcode/internal/cases"
)

var (
	labelPattern    = regexp.MustCompile(`^(Input|Output|Explanation|Example|Constraints|Note|Follow[- ]up)\b[^:\n]{0,20}?:?\s*(.*)$`)
	argumentPattern = regexp.MustCompile(`^\s*[A-Za-z_]\w*\s*=\s*`)
	bareKey         = regexp.MustCompile(`([{,]\s*)([A-Za-z_]\w*)\s*:`)
)

func parseExamples(statement string) []cases.Case {
	var all []cases.Case
	var section string
	var input, output []string
	flush := func() {
		if c := exampleCase(input, output); len(c.Args) > 0 {
			all = append(all, c)
		}
		input, output = nil, nil
	}

	for _, line := range strings.Split(statement, "\n") {
		line = strings.TrimSpace(line)
		if label := labelPattern.FindStringSubmatch(line); label != nil {
			section, line = label[1], label[2]
			if section == "Input" {
				flush()
			}
		}
		if line == "" {
			continue
		}
		switch section {
		case "Input":
			input = append(input, line)
		case "Output":
			output = append(output, line)
		}
	}
	flush()
	return all
}

func exampleCase(input, output []string) cases.Case {
	var c cases.Case
	if len(input) == 0 {
		return c
	}
	if argumentPattern.MatchString(input[0]) {
		c.Args = splitArguments(joinArgumentLines(input))
	} else {
		for _, line := range input {
			c.Args = append(c.Args, compact(line))
		}
	}
	for _, arg := range c.Args {
		if !json.Valid([]byte(arg)) {
			return cases.Case{}
		}
	}
	// In-place problems print "2, nums = [1,2,_]", where only the first value is returned.
	if want := compact(splitTopLevel(strings.Join(output, " "))[0]); json.Valid([]byte(want)) {
		c.Want = []string{want}
	}
	return c
}

func joinArgumentLines(lines []string) string {
	joined := lines[0]
	for _, line := range lines[1:] {
		if argumentPattern.MatchString(line) && !strings.HasSuffix(joined, ",") {
			joined += ","
		}
		joined += " " + line
	}
	return joined
}

func splitArguments(text string) []string {
	var args []string
	for _, part := range splitTopLevel(text) {
		args = append(args, compact(argumentPattern.ReplaceAllString(part, "")))
	}
	return args
}

func splitTopLevel(text string) []string {
	var parts []string
	depth, start := 0, 0
	inString := false
	for i := 0; i < len(text); i++ {
		switch char := text[i]; {
		case inString && char == '\\':
			i++
		case char == '"':
			inString = !inString
		case inString:
		case char == '[' || char == '{':
			depth++
		case char == ']' || char == '}':
			depth--
		case char == ',' && depth == 0:
			parts = append(parts, strings.TrimSpace(text[start:i]))
			start = i + 1
		}
	}
	return append(parts, strings.TrimSpace(text[start:]))
}

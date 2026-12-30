package cases

import (
	"encoding/json"
	"fmt"
	"strings"
)

const wantPrefix = "=>"

type Case struct {
	Args []string
	Want []string
}

func Parse(text string) ([]Case, error) {
	var parsed []Case
	var current Case
	flush := func() {
		if len(current.Args) > 0 || len(current.Want) > 0 {
			parsed = append(parsed, current)
		}
		current = Case{}
	}

	for i, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			flush()
			continue
		}
		value, isWant := strings.CutPrefix(line, wantPrefix)
		value = strings.TrimSpace(value)
		if !json.Valid([]byte(value)) {
			return nil, fmt.Errorf("cases.txt line %d is not a valid value: %s", i+1, line)
		}
		if isWant {
			current.Want = append(current.Want, value)
			continue
		}
		if len(current.Want) > 0 {
			return nil, fmt.Errorf("cases.txt line %d: put a blank line before the next case", i+1)
		}
		current.Args = append(current.Args, value)
	}
	flush()
	return parsed, nil
}

func Format(all []Case) string {
	var blocks []string
	for _, c := range all {
		lines := append([]string{}, c.Args...)
		for _, want := range c.Want {
			lines = append(lines, wantPrefix+" "+want)
		}
		blocks = append(blocks, strings.Join(lines, "\n"))
	}
	if len(blocks) == 0 {
		return ""
	}
	return strings.Join(blocks, "\n\n") + "\n"
}

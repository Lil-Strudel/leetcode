package judge

import (
	"encoding/json"
	"math"
	"slices"
	"strings"
)

type Mode string

const (
	Exact         Mode = "exact"
	Unordered     Mode = "unordered"
	DeepUnordered Mode = "unordered-deep"
)

const floatTolerance = 1e-5

func (m Mode) Next() Mode {
	switch m {
	case Unordered:
		return DeepUnordered
	case DeepUnordered:
		return Exact
	default:
		return Unordered
	}
}

func Accepts(got string, wants []string, mode Mode) bool {
	gotValue, err := parse(got)
	if err != nil {
		return false
	}
	return slices.ContainsFunc(wants, func(want string) bool {
		wantValue, err := parse(want)
		return err == nil && equal(arrange(gotValue, mode), arrange(wantValue, mode))
	})
}

func parse(text string) (any, error) {
	decoder := json.NewDecoder(strings.NewReader(text))
	decoder.UseNumber()
	var value any
	err := decoder.Decode(&value)
	return value, err
}

func arrange(value any, mode Mode) any {
	items, isList := value.([]any)
	if !isList || (mode != Unordered && mode != DeepUnordered) {
		return value
	}
	items = slices.Clone(items)
	if mode == DeepUnordered {
		for i := range items {
			items[i] = arrange(items[i], mode)
		}
	}
	slices.SortFunc(items, func(a, b any) int { return strings.Compare(text(a), text(b)) })
	return items
}

func text(value any) string {
	encoded, _ := json.Marshal(value)
	return string(encoded)
}

func equal(a, b any) bool {
	switch a := a.(type) {
	case []any:
		b, ok := b.([]any)
		return ok && slices.EqualFunc(a, b, equal)
	case json.Number:
		b, ok := b.(json.Number)
		return ok && equalNumbers(a, b)
	default:
		return text(a) == text(b)
	}
}

func equalNumbers(a, b json.Number) bool {
	if a == b {
		return true
	}
	if !strings.ContainsAny(string(a)+string(b), ".eE") {
		return false
	}
	x, errX := a.Float64()
	y, errY := b.Float64()
	return errX == nil && errY == nil && math.Abs(x-y) <= floatTolerance
}

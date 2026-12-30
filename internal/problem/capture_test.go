package problem

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Lil-Strudel/leetcode/internal/judge"
)

func TestTitleIsNotTakenFromANumberedList(t *testing.T) {
	capture := NewCapture()
	capture.Add("A string is valid if:\n\n1. Open brackets are closed by the same type.\n\nExample 1:\n\nInput: s = \"()\"\nOutput: true\n")
	if capture.Number != 0 || len(capture.Cases) != 1 {
		t.Fatalf("%+v", capture)
	}
	if piece, _ := capture.Add("20. Valid Parentheses"); piece != TitlePiece || capture.Slug != "valid-parentheses" {
		t.Fatalf("%q %+v", piece, capture)
	}
}

func TestExampleParsing(t *testing.T) {
	for _, test := range []struct{ name, text, args, want string }{
		{"commas in strings", `Input: s = "a, b = c", k = 2` + "\nOutput: \"x\"", `"a, b = c"|2`, `"x"`},
		{"return value with in-place note", "Input: nums = [1,1,2]\nOutput: 2, nums = [1,2,_]", "[1,1,2]", "2"},
		{"grid over several lines", "Input: grid = [\n  [\"1\",\"0\"],\n  [\"0\",\"1\"]\n]\nOutput: 2", `[["1","0"],["0","1"]]`, "2"},
		{"unquoted keys and no commas between arguments", "Input: \nt = 50\ncalls = [\n  {\"t\": 50, inputs: [1]},\n  {\"t\": 75, inputs: [2]}\n]\nOutput: [{\"t\": 125, inputs: [2]}]", `50|[{"t":50,"inputs":[1]},{"t":75,"inputs":[2]}]`, `[{"t":125,"inputs":[2]}]`},
		{"decimals", "Input: x = 2.00000, n = -2\nOutput: 0.25000\nExplanation: 2^-2", "2.00000|-2", "0.25000"},
	} {
		t.Run(test.name, func(t *testing.T) {
			all := parseExamples("Example 1:\n\n" + test.text + "\n\nConstraints:\n\n1 <= n\n")
			if len(all) != 1 || strings.Join(all[0].Args, "|") != test.args || strings.Join(all[0].Want, "|") != test.want {
				t.Fatalf("%+v", all)
			}
		})
	}
}

func TestEmptyStubsAreNotSolved(t *testing.T) {
	capture := NewCapture()
	capture.Add("61. Rotate List")
	capture.Add("/**\n * Definition\n * func (n *Node) Next() {}\n */\nfunc rotateRight(head *ListNode, k int) *ListNode {\n    \n}")
	capture.Add("function rotateRight(head: ListNode | null, k: number): ListNode | null {\n    \n};")
	p, err := capture.Save(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Solutions) != 2 || p.Solved(Go) || p.Solved(TypeScript) {
		t.Fatalf("%+v", p.Solutions)
	}
}

func TestSavingAgainKeepsExistingSolutions(t *testing.T) {
	root := t.TempDir()
	first := NewCapture()
	first.Add("1. Two Sum")
	first.Add("function twoSum() {\n    return 1\n}")
	if _, err := first.Save(root); err != nil {
		t.Fatal(err)
	}
	second := NewCapture()
	second.Add("1. Two Sum")
	second.Add("function twoSum() {\n    return 2\n}")
	second.Add("func twoSum() int {\n    return 2\n}")
	p, err := second.Save(root)
	if err == nil || p == nil {
		t.Fatalf("expected a warning and a problem, got %v and %v", err, p)
	}
	text, _ := os.ReadFile(filepath.Join(root, "problems", "0001-two-sum", "solution.ts"))
	if !strings.Contains(string(text), "return 1") || p.Solutions[Go] == nil {
		t.Fatalf("%s %+v", text, p)
	}
}

func TestPageDecidesStatusAndOrder(t *testing.T) {
	for _, test := range []struct {
		status, sentence string
		solved           bool
		compare          judge.Mode
	}{
		{"Solved\n", "Return the answer in any order.", true, judge.Unordered},
		{"Attempted\n", "Return the largest value.", false, judge.Exact},
		{"", "The edges are given in any order. Return the total.", true, judge.Exact},
	} {
		capture := NewCapture()
		capture.Add("1. Two Sum\n" + test.status + "Easy\n\n" + test.sentence + "\n\nExample 1:\n\nInput: n = 1\nOutput: 1\n")
		capture.Add("function twoSum(n: number) {\n    return n\n}")
		p, err := capture.Save(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		if p.Solved(TypeScript) != test.solved || p.Compare != test.compare {
			t.Errorf("%q: solved %v, compare %s", test.status+test.sentence, p.Solved(TypeScript), p.Compare)
		}
	}
}

package problem

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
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
	capture.Add("/**\n * Definition\n * func (n *Node) Next() {}\n */\nfunc rotateRight(head *ListNode, k int) *ListNode {\n    \n}")
	capture.Add("function rotateRight(head: ListNode | null, k: number): ListNode | null {\n    \n};")
	if capture.Solved || len(capture.Sources) != 2 {
		t.Fatalf("%+v", capture)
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

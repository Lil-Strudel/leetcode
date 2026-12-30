package runner

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Lil-Strudel/leetcode/internal/problem"
)

type fixture struct {
	name  string
	page  string
	ts    string
	go_   string
	cases int
}

var fixtures = []fixture{
	{
		name:  "function",
		cases: 2,
		page: `1. Two Sum
Easy
Topics
Return the indices of the two numbers that add up to target.

Example 1:

Input: nums = [2,7,11,15], target = 9
Output: [0,1]
Explanation: 2 + 7 = 9.

Example 2:

Input: nums = [3,2,4], target = 6
Output: [1,2]

Constraints:

2 <= nums.length
`,
		ts: `function twoSum(nums: number[], target: number): number[] {
    const seen = new Map<number, number>()
    for (let i = 0; i < nums.length; i++) {
        const other = seen.get(target - nums[i])
        if (other !== undefined) return [other, i]
        seen.set(nums[i], i)
    }
    return []
};`,
		go_: `func twoSum(nums []int, target int) []int {
    seen := map[int]int{}
    for i, num := range nums {
        if other, ok := seen[target-num]; ok {
            return []int{other, i}
        }
        seen[num] = i
    }
    return nil
}`,
	},
	{
		name:  "in place with a missing Go import",
		cases: 1,
		page: `75. Sort Colors
Medium

Example 1:

Input: nums = [2,0,2,1,1,0]
Output: [0,0,1,1,2,2]
`,
		ts: `/**
 Do not return anything, modify nums in-place instead.
 */
function sortColors(nums: number[]): void {
    nums.sort((a, b) => a - b)
};`,
		go_: `func sortColors(nums []int)  {
    sort.Ints(nums)
}`,
	},
	{
		name:  "list with a helper",
		cases: 3,
		page: `61. Rotate List
Medium

Example 1:

Input: head = [1,2,3,4,5], k = 2
Output: [4,5,1,2,3]

Example 2:

Input: head = [0,1,2], k = 4
Output: [2,0,1]

Example 3:

Input: head = [], k = 0
Output: []
`,
		ts: `/**
 * class ListNode {
 *     val: number
 * }
 */
const count = (head: ListNode | null): number => head ? 1 + count(head.next) : 0

function rotateRight(head: ListNode | null, k: number): ListNode | null {
    const length = count(head)
    if (!head || k % length === 0) return head
    let tail = head
    for (let i = 1; i < length - (k % length); i++) tail = tail.next!
    const start = tail.next!
    tail.next = null
    let end = start
    while (end.next) end = end.next
    end.next = head
    return start
};`,
		go_: `func count(head *ListNode) int {
    if head == nil {
        return 0
    }
    return 1 + count(head.Next)
}

func rotateRight(head *ListNode, k int) *ListNode {
    length := count(head)
    if head == nil || k%length == 0 {
        return head
    }
    tail := head
    for i := 1; i < length-k%length; i++ {
        tail = tail.Next
    }
    start := tail.Next
    tail.Next = nil
    end := start
    for end.Next != nil {
        end = end.Next
    }
    end.Next = head
    return start
}`,
	},
	{
		name:  "tree with gaps",
		cases: 2,
		page: `226. Invert Binary Tree
Easy

Example 1:

Input: root = [1,null,2,3,4]
Output: [1,2,null,4,3]

Example 2:

Input: root = []
Output: []
`,
		ts: `function invertTree(root: TreeNode | null): TreeNode | null {
    if (!root) return null
    return new TreeNode(root.val, invertTree(root.right), invertTree(root.left))
};`,
		go_: `func invertTree(root *TreeNode) *TreeNode {
    if root == nil {
        return nil
    }
    return &TreeNode{root.Val, invertTree(root.Right), invertTree(root.Left)}
}`,
	},
	{
		name:  "class",
		cases: 1,
		page: `146. LRU Cache
Medium

Example 1:

Input
["LRUCache", "put", "put", "get", "put", "get", "put", "get", "get", "get"]
[[2], [1, 1], [2, 2], [1], [3, 3], [2], [4, 4], [1], [3], [4]]
Output
[null, null, null, 1, null, -1, null, -1, 3, 4]

Explanation
LRUCache lRUCache = new LRUCache(2);
`,
		ts: `class LRUCache {
    private entries = new Map<number, number>()
    private capacity: number

    constructor(capacity: number) {
        this.capacity = capacity
    }

    get(key: number): number {
        const value = this.entries.get(key)
        if (value === undefined) return -1
        this.put(key, value)
        return value
    }

    put(key: number, value: number): void {
        this.entries.delete(key)
        this.entries.set(key, value)
        if (this.entries.size > this.capacity) this.entries.delete(this.entries.keys().next().value!)
    }
}`,
		go_: `type LRUCache struct {
    capacity int
    order    *list.List
    entries  map[int]*list.Element
}

func Constructor(capacity int) LRUCache {
    return LRUCache{capacity, list.New(), map[int]*list.Element{}}
}

func (this *LRUCache) Get(key int) int {
    element, ok := this.entries[key]
    if !ok {
        return -1
    }
    this.order.MoveToFront(element)
    return element.Value.([2]int)[1]
}

func (this *LRUCache) Put(key int, value int)  {
    if element, ok := this.entries[key]; ok {
        this.order.Remove(element)
    }
    this.entries[key] = this.order.PushFront([2]int{key, value})
    if this.order.Len() > this.capacity {
        oldest := this.order.Back()
        this.order.Remove(oldest)
        delete(this.entries, oldest.Value.([2]int)[0])
    }
}`,
	},
	{
		name:  "bytes",
		cases: 1,
		page: `344. Reverse String
Easy

Example 1:

Input: s = ["h","e","l"]
Output: ["l","e","h"]
`,
		ts: "function reverseString(s: string[]): void {\n    s.reverse()\n};",
		go_: `func reverseString(s []byte)  {
    slices.Reverse(s)
}`,
	},
}

func copyRepo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	for _, dir := range []string{"harness", "internal/cases", "internal/judge"} {
		if err := os.CopyFS(filepath.Join(root, dir), os.DirFS(filepath.Join("../..", dir))); err != nil {
			t.Fatal(err)
		}
	}
	for _, file := range []string{"go.mod", "go.sum"} {
		text, err := os.ReadFile(filepath.Join("../..", file))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, file), text, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func save(t *testing.T, root string, pieces ...string) *problem.Problem {
	t.Helper()
	capture := problem.NewCapture()
	for _, piece := range pieces {
		kind, err := capture.Add(piece)
		if err != nil || kind == problem.NoPiece {
			t.Fatalf("not recognised (%v): %s", err, piece)
		}
	}
	p, err := capture.Save(root)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestCopiedSolutionsPass(t *testing.T) {
	t.Parallel()
	root := copyRepo(t)
	for _, f := range fixtures {
		t.Run(f.name, func(t *testing.T) {
			t.Parallel()
			p := save(t, root, f.page, f.ts, f.go_)
			for _, lang := range problem.Langs {
				report := Run(context.Background(), root, p, lang, time.Minute)
				if !report.OK() || report.Passed() != f.cases {
					t.Errorf("%s: %+v", lang, report)
				}
				if !p.Solved(lang) {
					t.Errorf("%s should be marked solved", lang)
				}
			}
			if source, _ := p.PasteableSource(problem.TypeScript); source != strings.TrimSpace(f.ts)+"\n" {
				t.Errorf("the TypeScript source changed:\n%s", source)
			}
			if source, _ := p.PasteableSource(problem.Go); strings.Contains(source, "package ") {
				t.Errorf("the Go source still has a package line:\n%s", source)
			}
		})
	}
}

const failingPage = "9001. Failing\nEasy\n\nExample 1:\n\nInput: n = 1\nOutput: 1\n\nExample 2:\n\nInput: n = 2\nOutput: 2\n"

func TestFailuresAreReported(t *testing.T) {
	t.Parallel()
	root := copyRepo(t)
	p := save(t, root, failingPage,
		"function failing(n: number): number {\n    console.log('seen', n)\n    if (n === 2) throw new Error('boom')\n    return 5\n}",
		"func failing(n int) int {\n    fmt.Println(\"seen\", n)\n    if n == 2 {\n        panic(\"boom\")\n    }\n    return 5\n}")
	for _, lang := range problem.Langs {
		report := Run(context.Background(), root, p, lang, time.Minute)
		if report.OK() || len(report.Cases) != 2 {
			t.Fatalf("%s: %+v", lang, report)
		}
		wrong, crashed := report.Cases[0], report.Cases[1]
		if wrong.Got != "5" || wrong.Output != "seen 1\n" || wrong.Verdict != Failed {
			t.Errorf("%s wrong answer: %+v", lang, wrong)
		}
		if !strings.Contains(crashed.Error, "boom") || !strings.Contains(crashed.Error, lang.FileName()+":") {
			t.Errorf("%s crash: %+v", lang, crashed)
		}
	}
}

func TestInfiniteLoopsTimeOut(t *testing.T) {
	t.Parallel()
	root := copyRepo(t)
	p := save(t, root, failingPage,
		"function failing(n: number): number {\n    while (n === 2) {}\n    return n\n}",
		"func failing(n int) int {\n    for n == 2 {\n    }\n    return n\n}")
	for _, lang := range problem.Langs {
		report := Run(context.Background(), root, p, lang, 3*time.Second)
		if !report.TimedOut || report.Passed() != 1 || report.OK() {
			t.Errorf("%s: %+v", lang, report)
		}
	}
}

func TestBrokenCodeShowsCompilerOutput(t *testing.T) {
	t.Parallel()
	root := copyRepo(t)
	p := save(t, root, failingPage,
		"function failing(n: number): number {\n    return n\n}",
		"func failing(n int) int {\n    return n\n}")
	broken := map[problem.Lang]string{
		problem.TypeScript: "function failing(n: number): number {\n    return (n\n}\n",
		problem.Go:         "package solution\n\nfunc failing(n int) int {\n\treturn missing\n}\n",
	}
	for _, lang := range problem.Langs {
		if err := os.WriteFile(p.Path(lang.FileName()), []byte(broken[lang]), 0o644); err != nil {
			t.Fatal(err)
		}
		report := Run(context.Background(), root, p, lang, time.Minute)
		if report.Err == nil || !strings.Contains(report.RawOutput, lang.FileName()) {
			t.Errorf("%s: %+v", lang, report)
		}
	}
}

const tinyURLPage = "535. Encode and Decode TinyURL\nMedium\n\nExample 1:\n\nInput: url = \"https://a.test/b\"\nOutput: \"https://a.test/b\"\n"

const debouncePage = `2627. Debounce
Medium

Example 1:

Input: 
t = 50
calls = [
  {"t": 50, inputs: [1]},
  {"t": 75, inputs: [2]}
]
Output: [{"t": 125, inputs: [2]}]

Example 2:

Input: 
t = 150
calls = [
  {"t": 300, inputs: [3, 4]},
  {"t": 300, inputs: [5, 6]}
]
Output: [{"t": 450, inputs: [5, 6]}]

Example 3:

Input: 
t = 20
calls = [
  {"t": 0, inputs: []},
  {"t": 10, inputs: [1]}
]
Output: [{"t": 30, inputs: [1]}]

Example 4:

Input: 
t = 5
calls = [
  {"t": 0, inputs: [7]},
  {"t": 9, inputs: [8]}
]
Output: [{"t": 5, inputs: [7]}, {"t": 14, inputs: [8]}]
`

func TestTypeScriptOnlyShapes(t *testing.T) {
	t.Parallel()
	root := copyRepo(t)
	for _, test := range []struct {
		name, page, right, wrong string
		cases                    int
	}{
		{
			"round trip", tinyURLPage,
			"const urls: string[] = []\nfunction encode(url: string): string {\n    return `${urls.push(url) - 1}`\n}\nfunction decode(short: string): string {\n    return urls[Number(short)]\n}",
			"function encode(url: string): string {\n    return url\n}\nfunction decode(short: string): string {\n    return short + '?'\n}",
			1,
		},
		{
			"timed calls", debouncePage,
			"function debounce(fn: Function, t: number) {\n    let timer: NodeJS.Timeout\n    return (...args) => {\n        clearTimeout(timer)\n        timer = setTimeout(() => fn(...args), t)\n    }\n}",
			"function debounce(fn: Function, t: number) {\n    return (...args) => setTimeout(() => fn(...args), t)\n}",
			4,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			p := save(t, root, test.page, test.right)
			if report := Run(context.Background(), root, p, problem.TypeScript, time.Minute); report.Passed() != test.cases {
				t.Errorf("right answer: %+v", report)
			}
			if err := os.WriteFile(p.Path("solution.ts"), []byte(test.wrong), 0o644); err != nil {
				t.Fatal(err)
			}
			if report := Run(context.Background(), root, p, problem.TypeScript, time.Minute); report.OK() || len(report.Cases) != test.cases {
				t.Errorf("wrong answer: %+v", report)
			}
		})
	}
}

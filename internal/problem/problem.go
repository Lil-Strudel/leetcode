package problem

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/Lil-Strudel/leetcode/internal/cases"
	"github.com/Lil-Strudel/leetcode/internal/judge"
)

type Lang string

const (
	TypeScript Lang = "ts"
	Go         Lang = "go"
)

var Langs = []Lang{TypeScript, Go}

func (l Lang) Name() string {
	if l == Go {
		return "Go"
	}
	return "TypeScript"
}

func (l Lang) FileName() string { return "solution." + string(l) }

type Solution struct {
	Entry    string `json:"entry"`
	Then     string `json:"then,omitempty"`
	Solved   bool   `json:"solved"`
	SolvedOn string `json:"solvedOn,omitempty"`
}

type Problem struct {
	Number     int                `json:"number"`
	Title      string             `json:"title"`
	Slug       string             `json:"slug"`
	Difficulty string             `json:"difficulty,omitempty"`
	Compare    judge.Mode         `json:"compare"`
	Manual     bool               `json:"manual"`
	Solutions  map[Lang]*Solution `json:"solutions"`

	Dir string `json:"-"`
}

func (p *Problem) URL() string { return "https://leetcode.com/problems/" + p.Slug + "/" }

func (p *Problem) Path(name string) string { return filepath.Join(p.Dir, name) }

func (p *Problem) Solved(lang Lang) bool {
	solution := p.Solutions[lang]
	return solution != nil && solution.Solved
}

func (p *Problem) LastSolvedOn() string {
	last := ""
	for _, solution := range p.Solutions {
		last = max(last, solution.SolvedOn)
	}
	return last
}

func (p *Problem) ToggleSolved(lang Lang) {
	solution := p.Solutions[lang]
	if solution == nil {
		return
	}
	solution.Solved = !solution.Solved
	solution.SolvedOn = ""
	if solution.Solved {
		solution.SolvedOn = time.Now().Format(time.DateOnly)
	}
}

func (p *Problem) Save() error {
	text, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(p.Path("problem.json"), append(text, '\n'), 0o644)
}

func (p *Problem) Cases() ([]cases.Case, error) {
	text, err := os.ReadFile(p.Path("cases.txt"))
	if err != nil {
		return nil, err
	}
	return cases.Parse(string(text))
}

func (p *Problem) Statement() string {
	text, err := os.ReadFile(p.Path("statement.txt"))
	if err != nil {
		return ""
	}
	return string(text)
}

func (p *Problem) PasteableSource(lang Lang) (string, error) {
	text, err := os.ReadFile(p.Path(lang.FileName()))
	if err != nil {
		return "", err
	}
	if lang == Go {
		return strings.TrimPrefix(string(text), goPackageLine), nil
	}
	return string(text), nil
}

func Load(dir string) (*Problem, error) {
	text, err := os.ReadFile(filepath.Join(dir, "problem.json"))
	if err != nil {
		return nil, err
	}
	p := &Problem{Dir: dir}
	if err := json.Unmarshal(text, p); err != nil {
		return nil, fmt.Errorf("%s: %w", dir, err)
	}
	if p.Solutions == nil {
		p.Solutions = map[Lang]*Solution{}
	}
	if p.Compare == "" {
		p.Compare = judge.Exact
	}
	return p, nil
}

func LoadAll(root string) ([]*Problem, error) {
	entries, err := os.ReadDir(filepath.Join(root, "problems"))
	if err != nil {
		return nil, err
	}
	var all []*Problem
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		p, err := Load(filepath.Join(root, "problems", entry.Name()))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		all = append(all, p)
	}
	slices.SortFunc(all, func(a, b *Problem) int { return cmp.Compare(a.Number, b.Number) })
	return all, nil
}

func Find(root, query string) (*Problem, error) {
	all, err := LoadAll(root)
	if err != nil {
		return nil, err
	}
	for _, p := range all {
		if p.Slug == query || strconv.Itoa(p.Number) == query {
			return p, nil
		}
	}
	return nil, fmt.Errorf("no problem %q in %s", query, filepath.Join(root, "problems"))
}

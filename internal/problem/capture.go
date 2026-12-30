package problem

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/Lil-Strudel/leetcode/internal/cases"
	"github.com/Lil-Strudel/leetcode/internal/judge"
)

type Capture struct {
	Number     int
	Title      string
	Slug       string
	Difficulty string
	Statement  string
	Cases      []cases.Case
	Sources    map[Lang]string
	Solved     bool
	Attempted  bool
	Compare    judge.Mode
}

type Piece string

const (
	NoPiece     Piece = ""
	PagePiece   Piece = "problem page"
	TitlePiece  Piece = "title"
	LinkPiece   Piece = "link"
	SourcePiece Piece = "code"
)

var (
	linkPattern       = regexp.MustCompile(`^\s*https?://(?:www\.)?leetcode\.com/problems/([a-z0-9-]+)\S*\s*$`)
	titlePattern      = regexp.MustCompile(`(?m)^[ \t]*(\d{1,5})\.[ \t]+(\S.*?)[ \t]*$`)
	difficultyPattern = regexp.MustCompile(`(?m)^[ \t]*(Easy|Medium|Hard)[ \t]*$`)
	examplePattern    = regexp.MustCompile(`(?m)^[ \t]*Example(?:[ \t]*\d+)?[ \t]*:?[ \t]*$`)
	attemptedPattern  = regexp.MustCompile(`(?m)^[ \t]*Attempted[ \t]*$`)
	anyOrderPattern   = regexp.MustCompile(`(?i)\breturn\b[^.\n]*\bin any order\b`)
	footerPattern     = regexp.MustCompile(`(?m)^[ \t]*(?:Seen this question in a real interview before\?|Accepted)`)
	goPattern         = regexp.MustCompile(`(?m)^(?:func\s|type\s+\w+\s+struct\b|package\s+\w+\s*$)`)
	slugSeparators    = regexp.MustCompile(`[^a-z0-9]+`)
)

func NewCapture() *Capture {
	return &Capture{Sources: map[Lang]string{}, Compare: judge.Exact}
}

func (c *Capture) Add(text string) (Piece, error) {
	text = strings.NewReplacer("\r\n", "\n", "\u00a0", " ", "\u200b", "").Replace(text)
	if link := linkPattern.FindStringSubmatch(text); link != nil {
		c.Slug = link[1]
		return LinkPiece, nil
	}
	if example := examplePattern.FindStringIndex(text); example != nil {
		c.addPage(text, example[0])
		return PagePiece, nil
	}
	if goPattern.MatchString(text) {
		source, err := prepareGo(text)
		if err != nil {
			return NoPiece, err
		}
		shape, err := inspectGo(source)
		if err != nil {
			return NoPiece, err
		}
		c.addSource(Go, source, shape.isFilled)
		return SourcePiece, nil
	}
	if tsFunction.MatchString(text) || tsClass.MatchString(text) {
		shape, err := inspectTypeScript(text)
		if err != nil {
			return NoPiece, err
		}
		c.addSource(TypeScript, strings.TrimSpace(text)+"\n", shape.isFilled)
		return SourcePiece, nil
	}
	if title := titlePattern.FindStringSubmatch(text); title != nil && !strings.Contains(strings.TrimSpace(text), "\n") {
		c.setTitle(title)
		return TitlePiece, nil
	}
	return NoPiece, nil
}

func (c *Capture) addSource(lang Lang, source string, isFilled bool) {
	c.Sources[lang] = source
	c.Solved = c.Solved || isFilled
}

func (c *Capture) addPage(text string, exampleAt int) {
	intro := text[:exampleAt]
	start := 0
	if difficulty := difficultyPattern.FindStringSubmatchIndex(intro); difficulty != nil {
		c.Difficulty = intro[difficulty[2]:difficulty[3]]
		if titles := titlePattern.FindAllStringSubmatchIndex(intro[:difficulty[0]], -1); len(titles) > 0 {
			last := titles[len(titles)-1]
			start = last[0]
			c.Attempted = attemptedPattern.MatchString(intro[start:difficulty[0]])
			c.setTitle([]string{"", intro[last[2]:last[3]], intro[last[4]:last[5]]})
		}
	}
	statement := text[start:]
	if footer := footerPattern.FindStringIndex(statement[exampleAt-start:]); footer != nil {
		statement = statement[:exampleAt-start+footer[0]]
	}
	c.Statement = strings.TrimSpace(statement) + "\n"
	c.Cases = parseExamples(statement)
	c.Compare = judge.Exact
	if anyOrderPattern.MatchString(statement) {
		c.Compare = judge.Unordered
	}
}

func (c *Capture) setTitle(match []string) {
	c.Number, _ = strconv.Atoi(match[1])
	c.Title = match[2]
	apostropheless := strings.NewReplacer("'", "", "’", "").Replace(strings.ToLower(c.Title))
	c.Slug = strings.Trim(slugSeparators.ReplaceAllString(apostropheless, "-"), "-")
}

func (c *Capture) Missing() []string {
	var missing []string
	if c.Number == 0 {
		missing = append(missing, "the numbered title")
	}
	if len(c.Sources) == 0 {
		missing = append(missing, "code in at least one language")
	}
	return missing
}

func (c *Capture) Save(root string) (*Problem, error) {
	if missing := c.Missing(); len(missing) > 0 {
		return nil, fmt.Errorf("still need %s", strings.Join(missing, " and "))
	}
	p, err := Find(root, strconv.Itoa(c.Number))
	if err != nil {
		p = &Problem{
			Number: c.Number, Title: c.Title, Slug: c.Slug, Compare: c.Compare,
			Solutions: map[Lang]*Solution{},
			Dir:       filepath.Join(root, "problems", fmt.Sprintf("%04d-%s", c.Number, c.Slug)),
		}
		if err := os.MkdirAll(p.Dir, 0o755); err != nil {
			return nil, err
		}
	}
	if c.Difficulty != "" {
		p.Difficulty = c.Difficulty
	}
	if existing, _ := os.ReadFile(p.Path("cases.txt")); len(existing) == 0 {
		if err := os.WriteFile(p.Path("cases.txt"), []byte(cases.Format(c.Cases)), 0o644); err != nil {
			return nil, err
		}
	}
	if c.Statement != "" {
		if err := os.WriteFile(p.Path("statement.txt"), []byte(c.Statement), 0o644); err != nil {
			return nil, err
		}
	}

	var kept error
	for _, lang := range Langs {
		source, captured := c.Sources[lang]
		if !captured {
			continue
		}
		err := p.addSolution(lang, source, c.Solved && !c.Attempted)
		if errors.Is(err, os.ErrExist) {
			kept = errors.Join(kept, fmt.Errorf("kept your existing %s solution", lang.Name()))
			continue
		}
		if err != nil {
			return nil, err
		}
	}
	return p, errors.Join(p.Save(), kept)
}

// LeetCode gives a function the same name in every language. Go classes are the exception,
// since their entry is always Constructor.
func (c *Capture) BelongsElsewhere(root string) bool {
	p, err := Find(root, strconv.Itoa(c.Number))
	if err != nil {
		return false
	}
	for lang, source := range c.Sources {
		entry, err := entryPoint(lang, source)
		if err != nil || entry == goConstructor {
			continue
		}
		for _, solution := range p.Solutions {
			if solution.Entry != goConstructor && solution.Entry != entry {
				return true
			}
		}
	}
	return false
}

func entryPoint(lang Lang, source string) (string, error) {
	if lang == Go {
		shape, err := inspectGo(source)
		return shape.entry, err
	}
	shape, err := inspectTypeScript(source)
	return shape.entry, err
}

func (p *Problem) addSolution(lang Lang, source string, solved bool) error {
	solution := &Solution{Solved: solved}
	glue := map[string]string{}
	if lang == Go {
		shape, err := inspectGo(source)
		if err != nil {
			return err
		}
		solution.Entry = shape.entry
		glue = goGlue(shape)
	} else {
		shape, err := inspectTypeScript(source)
		if err != nil {
			return err
		}
		solution.Entry, solution.Then = shape.entry, shape.then
	}
	if err := writeNew(p.Path(lang.FileName()), source); err != nil {
		return err
	}
	for name, text := range glue {
		if err := os.WriteFile(p.Path(name), []byte(text), 0o644); err != nil {
			return err
		}
	}
	p.Solutions[lang] = solution
	return nil
}

func goGlue(shape goShape) map[string]string {
	const harnessImport = "import \"github.com/Lil-Strudel/leetcode/harness\"\n\n"
	run := "Run"
	if shape.isClass {
		run = "RunClass"
	}
	glue := map[string]string{
		"solution_test.go": goPackageLine +
			"import (\n\t\"testing\"\n\n\t\"github.com/Lil-Strudel/leetcode/harness\"\n)\n\n" +
			"func TestCases(t *testing.T) { harness." + run + "(t, " + shape.entry + ") }\n",
	}
	if len(shape.usesNodes) > 0 {
		types := goPackageLine + harnessImport
		for _, name := range shape.usesNodes {
			types += "type " + name + " = harness." + name + "\n"
		}
		glue["types.go"] = types
	}
	return glue
}

func writeNew(path, text string) error {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	_, err = file.WriteString(text)
	return errors.Join(err, file.Close())
}

func compact(text string) string {
	for _, candidate := range []string{text, bareKey.ReplaceAllString(text, `$1"$2":`)} {
		var out bytes.Buffer
		if json.Compact(&out, []byte(candidate)) == nil {
			return out.String()
		}
	}
	return strings.TrimSpace(text)
}

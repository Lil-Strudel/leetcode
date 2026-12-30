package problem

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"regexp"
	"slices"
	"strings"
)

const (
	goPackageLine = "package solution\n\n"
	goConstructor = "Constructor"
)

// LeetCode imports these for you, so solutions copied from it often lack the import lines.
var importPaths = map[string]string{
	"bits": "math/bits", "bytes": "bytes", "cmp": "cmp", "errors": "errors", "fmt": "fmt",
	"heap": "container/heap", "list": "container/list", "maps": "maps", "math": "math",
	"rand": "math/rand", "ring": "container/ring", "slices": "slices", "sort": "sort",
	"strconv": "strconv", "strings": "strings", "sync": "sync", "unicode": "unicode",
}

// These problems accept any encoding, so LeetCode only checks that the second function undoes the first.
var roundTrips = [][2]string{{"encode", "decode"}, {"serialize", "deserialize"}}

var (
	goPackageClause = regexp.MustCompile(`(?m)^package \w+\s*\n+`)
	tsFunction      = regexp.MustCompile(`(?m)^(?:export\s+)?(?:async\s+)?function\s*\*?\s*(\w+)|^(?:export\s+)?(?:const|let|var)\s+(\w+)\s*(?::[^=]+)?=\s*(?:async\s*)?(?:function\b|\()`)
	tsClass         = regexp.MustCompile(`(?m)^(?:export\s+)?class\s+(\w+)`)
	tsBody          = regexp.MustCompile(`\{[^{}]*\}`)
	declarationEnd  = regexp.MustCompile(`(?m)^(?:[})]|(?:export|async|func|function|class|const|let|var|type)\b)`)
	comments        = regexp.MustCompile(`(?s)/\*.*?\*/|//[^\n]*`)
)

func prepareGo(source string) (string, error) {
	source = goPackageClause.ReplaceAllString(source, "")
	source = goPackageLine + strings.TrimSpace(source) + "\n"
	file, err := parseGo(source)
	if err != nil {
		return "", err
	}
	missing := missingImports(file)
	if len(missing) == 0 {
		return source, nil
	}
	block := "import (\n\t\"" + strings.Join(missing, "\"\n\t\"") + "\"\n)\n\n"
	return goPackageLine + block + strings.TrimPrefix(source, goPackageLine), nil
}

func parseGo(source string) (*ast.File, error) {
	file, err := parser.ParseFile(token.NewFileSet(), "solution.go", source, 0)
	if err != nil {
		return nil, fmt.Errorf("the Go code doesn't parse: %w", err)
	}
	return file, nil
}

func missingImports(file *ast.File) []string {
	imported := map[string]bool{}
	for _, spec := range file.Imports {
		imported[strings.Trim(spec.Path.Value, `"`)] = true
	}
	unresolved := map[*ast.Ident]bool{}
	for _, ident := range file.Unresolved {
		unresolved[ident] = true
	}
	var missing []string
	ast.Inspect(file, func(node ast.Node) bool {
		selector, ok := node.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		ident, ok := selector.X.(*ast.Ident)
		if !ok || !unresolved[ident] {
			return true
		}
		if path := importPaths[ident.Name]; path != "" && !imported[path] {
			missing = append(missing, path)
		}
		return true
	})
	slices.Sort(missing)
	return slices.Compact(missing)
}

type goShape struct {
	entry     string
	isClass   bool
	usesNodes []string
	isFilled  bool
}

func inspectGo(source string) (goShape, error) {
	file, err := parseGo(source)
	if err != nil {
		return goShape{}, err
	}
	shape := goShape{}
	var functions []string
	for _, declaration := range file.Decls {
		fn, ok := declaration.(*ast.FuncDecl)
		if !ok {
			continue
		}
		shape.isFilled = shape.isFilled || len(fn.Body.List) > 0
		if fn.Recv == nil {
			functions = append(functions, fn.Name.Name)
		}
	}
	for _, name := range []string{"ListNode", "TreeNode"} {
		if slices.ContainsFunc(file.Unresolved, func(ident *ast.Ident) bool { return ident.Name == name }) {
			shape.usesNodes = append(shape.usesNodes, name)
		}
	}
	if slices.Contains(functions, goConstructor) {
		shape.entry, shape.isClass = goConstructor, true
		return shape, nil
	}
	if len(functions) == 0 {
		return goShape{}, fmt.Errorf("no function found in the Go code")
	}
	shape.entry = uncalled(functions, source)
	return shape, nil
}

type tsShape struct {
	entry    string
	then     string
	isFilled bool
}

func inspectTypeScript(source string) (tsShape, error) {
	code := comments.ReplaceAllString(source, "")
	shape := tsShape{isFilled: slices.ContainsFunc(tsBody.FindAllString(code, -1), func(body string) bool {
		return strings.TrimSpace(strings.Trim(body, "{}")) != ""
	})}

	var functions []string
	for _, match := range tsFunction.FindAllStringSubmatch(code, -1) {
		functions = append(functions, match[1]+match[2])
	}
	for _, pair := range roundTrips {
		if slices.Contains(functions, pair[0]) && slices.Contains(functions, pair[1]) {
			shape.entry, shape.then = pair[0], pair[1]
			return shape, nil
		}
	}
	if len(functions) > 0 {
		shape.entry = uncalled(functions, code)
		return shape, nil
	}
	var classes []string
	for _, match := range tsClass.FindAllStringSubmatch(code, -1) {
		classes = append(classes, match[1])
	}
	if len(classes) == 0 {
		return tsShape{}, fmt.Errorf("no function or class found in the TypeScript code")
	}
	shape.entry = uncalled(classes, code)
	return shape, nil
}

// LeetCode calls the one function that no other function calls. Helpers are called by it, and
// it may call itself, so mentions inside its own body are the only ones allowed.
func uncalled(names []string, code string) string {
	fewest, entry := -1, names[0]
	for _, name := range names {
		mentions := len(regexp.MustCompile(`\b`+name+`\b`).FindAllString(outside(code, name), -1))
		if fewest == -1 || mentions < fewest {
			fewest, entry = mentions, name
		}
	}
	return entry
}

func outside(code, name string) string {
	declaration := regexp.MustCompile(`(?m)^.*\b(?:func|function|class|const|let|var)\s+` + name + `\b`).FindStringIndex(code)
	if declaration == nil {
		return code
	}
	rest := code[declaration[1]:]
	if end := declarationEnd.FindStringIndex(rest); end != nil {
		return code[:declaration[0]] + rest[end[0]:]
	}
	return code[:declaration[0]]
}

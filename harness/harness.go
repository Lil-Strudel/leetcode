package harness

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"reflect"
	"runtime/debug"
	"strings"
	"testing"
	"time"

	"github.com/Lil-Strudel/leetcode/internal/cases"
	"github.com/Lil-Strudel/leetcode/internal/judge"
)

const (
	ResultsEnv     = "LC_RESULTS"
	maxOutputBytes = 64 << 10
)

type Result struct {
	Got    string `json:"got"`
	Error  string `json:"error"`
	Output string `json:"output"`
	Nanos  int64  `json:"nanos"`
}

type solver func(args []string) (got string, elapsed time.Duration, err error)

func Run(t *testing.T, solution any) {
	t.Helper()
	fn := reflect.ValueOf(solution)
	runCases(t, func(raw []string) (string, time.Duration, error) {
		args, err := decodeArgs(raw, paramTypes(fn))
		if err != nil {
			return "", 0, err
		}
		start := time.Now()
		returned := fn.Call(args)
		elapsed := time.Since(start)
		if len(returned) == 0 {
			return encode(args[0]), elapsed, nil
		}
		return encode(returned[0]), elapsed, nil
	})
}

func RunClass(t *testing.T, constructor any) {
	t.Helper()
	construct := reflect.ValueOf(constructor)
	runCases(t, func(raw []string) (string, time.Duration, error) {
		names, params, err := decodeCalls(raw)
		if err != nil {
			return "", 0, err
		}
		args, err := decodeArgs(params[0], paramTypes(construct))
		if err != nil {
			return "", 0, err
		}
		start := time.Now()
		object := addressable(construct.Call(args)[0])
		results := []string{"null"}
		for i, name := range names[1:] {
			method := object.MethodByName(strings.ToUpper(name[:1]) + name[1:])
			if !method.IsValid() {
				return "", 0, fmt.Errorf("the solution has no method %s", name)
			}
			args, err := decodeArgs(params[i+1], paramTypes(method))
			if err != nil {
				return "", 0, fmt.Errorf("%s: %w", name, err)
			}
			returned := method.Call(args)
			if len(returned) == 0 {
				results = append(results, "null")
			} else {
				results = append(results, encode(returned[0]))
			}
		}
		return "[" + strings.Join(results, ",") + "]", time.Since(start), nil
	})
}

func addressable(object reflect.Value) reflect.Value {
	if object.Kind() == reflect.Pointer {
		return object
	}
	pointer := reflect.New(object.Type())
	pointer.Elem().Set(object)
	return pointer
}

func decodeCalls(raw []string) (names []string, params [][]string, err error) {
	if len(raw) != 2 {
		return nil, nil, fmt.Errorf("a class case needs a line of method names and a line of arguments")
	}
	if err := json.Unmarshal([]byte(raw[0]), &names); err != nil {
		return nil, nil, err
	}
	var calls [][]json.RawMessage
	if err := json.Unmarshal([]byte(raw[1]), &calls); err != nil {
		return nil, nil, err
	}
	if len(names) == 0 || len(names) != len(calls) {
		return nil, nil, fmt.Errorf("the case has %d method names but %d argument lists", len(names), len(calls))
	}
	for _, call := range calls {
		args := make([]string, len(call))
		for i := range call {
			args[i] = string(call[i])
		}
		params = append(params, args)
	}
	return names, params, nil
}

func paramTypes(fn reflect.Value) []reflect.Type {
	types := make([]reflect.Type, fn.Type().NumIn())
	for i := range types {
		types[i] = fn.Type().In(i)
	}
	return types
}

func runCases(t *testing.T, solve solver) {
	t.Helper()
	text, err := os.ReadFile("cases.txt")
	if err != nil {
		t.Fatal(err)
	}
	all, err := cases.Parse(string(text))
	if err != nil {
		t.Fatal(err)
	}
	mode := compareMode(t)
	report := reporter(t)

	for i, c := range all {
		t.Run(fmt.Sprintf("case %d", i+1), func(t *testing.T) {
			result := runCase(solve, c.Args, report != nil)
			if report != nil {
				report(result)
			}
			if result.Error != "" {
				t.Fatal(result.Error)
			}
			if len(c.Want) > 0 && !judge.Accepts(result.Got, c.Want, mode) {
				t.Errorf("got %s, want %s", result.Got, strings.Join(c.Want, " or "))
			}
		})
	}
}

func compareMode(t *testing.T) judge.Mode {
	var settings struct{ Compare judge.Mode }
	text, err := os.ReadFile("problem.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(text, &settings); err != nil {
		t.Fatal(err)
	}
	return settings.Compare
}

func reporter(t *testing.T) func(Result) {
	path := os.Getenv(ResultsEnv)
	if path == "" {
		return nil
	}
	file, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { file.Close() })
	encoder := json.NewEncoder(file)
	return func(result Result) {
		if err := encoder.Encode(result); err != nil {
			t.Fatal(err)
		}
	}
}

func runCase(solve solver, args []string, captureOutput bool) (result Result) {
	if captureOutput {
		finish := captureStdout()
		defer func() { result.Output = finish() }()
	}
	defer func() {
		if reason := recover(); reason != nil {
			result.Error = fmt.Sprintf("panic: %v\n%s", reason, solutionFrames(string(debug.Stack())))
		}
	}()
	got, elapsed, err := solve(args)
	if err != nil {
		return Result{Error: err.Error()}
	}
	return Result{Got: got, Nanos: elapsed.Nanoseconds()}
}

func captureStdout() (finish func() string) {
	original := os.Stdout
	reader, writer, err := os.Pipe()
	if err != nil {
		return func() string { return "" }
	}
	os.Stdout = writer
	captured := make(chan string)
	go func() {
		text, _ := io.ReadAll(io.LimitReader(reader, maxOutputBytes))
		io.Copy(io.Discard, reader)
		captured <- string(text)
	}()
	return func() string {
		os.Stdout = original
		writer.Close()
		return <-captured
	}
}

func solutionFrames(stack string) string {
	var frames []string
	for _, line := range strings.Split(stack, "\n") {
		if at := strings.Index(line, "/solution.go:"); at >= 0 {
			frame, _, _ := strings.Cut(line[at+1:], " ")
			frames = append(frames, "  at "+frame)
		}
	}
	return strings.Join(frames[:min(len(frames), 8)], "\n")
}

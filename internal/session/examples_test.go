package session

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/engine"
)

func TestExamplesAreChosenByPriceAlone(t *testing.T) {
	all := []jobChange{{"cheap", -30}, {"near", 1}, {"same", 0}, {"dear", 40}}
	jobs, as := chosen(all, 2)
	got := []string{}
	for _, job := range jobs {
		got = append(got, job.job+": "+strings.Join(as[job.job], ", "))
	}
	want := []string{"near: typical", "cheap: largest saving", "dear: largest loss"}
	if !slices.Equal(got, want) {
		t.Fatalf("chosen %q, want %q", got, want)
	}
	jobs, as = chosen([]jobChange{{"dear", 8}, {"dearer", 40}}, 40)
	if len(jobs) != 1 || !slices.Equal(as["dearer"], []string{"typical", "largest loss"}) {
		t.Fatalf("one job that is both is shown once, and no saving is made up: %v %v", jobs, as)
	}
}

func TestExamplesReadEachCallOnce(t *testing.T) {
	stream := `{"type":"system","subtype":"init"}
{"type":"assistant","message":{"content":[{"type":"text","text":"Looking."},{"type":"tool_use","id":"a","name":"Bash","input":{"command":"cd /work/repo && go test ./...\necho done"}}]}}
{"type":"assistant","message":{"content":[{"type":"tool_use","id":"a","name":"Bash","input":{"command":"again"}}]}}
{"type":"user","message":{"content":"a text"}}
{"type":"assistant","message":{"content":[{"type":"tool_use","id":"b","name":"Read","input":{"file_path":"/work/repo/a/b.go"}}]}}
`
	got, err := callsIn(bufio.NewReader(strings.NewReader(stream)))
	want := []ExampleCall{{"Bash", "go test ./... \u2026"}, {"Read", "a/b.go"}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("calls %q %v, want %q", got, err, want)
	}
	if long := oneLine(strings.Repeat("x", 400)); len([]rune(long)) != longCall+2 {
		t.Fatalf("a long command is not cut: %d", len([]rune(long)))
	}
}

func publishedExamples(t *testing.T) map[string]*Examples {
	t.Helper()
	paths, err := filepath.Glob(filepath.Join("..", "..", "results", "evidence", "*", ExamplesFile))
	if err != nil || len(paths) == 0 {
		t.Fatal("no examples are published", err)
	}
	out := map[string]*Examples{}
	for _, path := range paths {
		found := &Examples{}
		if err := readJSON(path, found); err != nil {
			t.Fatal(err)
		}
		if name := filepath.Base(filepath.Dir(path)); found.Case != name {
			t.Fatalf("%s says it is of %s", path, found.Case)
		}
		out[path] = found
	}
	return out
}

func TestExamplesAreThePublishedSessions(t *testing.T) {
	for path, found := range publishedExamples(t) {
		arms, changes := []string{}, []string{}
		for i := range found.Tools {
			tool := &found.Tools[i]
			arms = append(arms, tool.Tool)
			for j := range tool.Pairs {
				pair := &tool.Pairs[j]
				pair.Without.Calls, pair.With.Calls = nil, nil
				if pair.Without.Diff+pair.With.Diff != "" {
					changes = append(changes, tool.Tool)
				}
			}
		}
		want, err := ExamplesOf(filepath.Join("..", ".."), found.Case, arms, changes, func(Row) ([]ExampleCall, error) { return nil, nil })
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(found, want) {
			t.Errorf("%s is not what the published recording and the rule give; write it again with sessions examples", path)
		}
	}
}

var private = regexp.MustCompile(`/home/(?:[^d.]|d[^e]|de[^v])|/Users/|session_id|toolu_|msg_0|req_0|plan_limit|resetsAt|organization|account_id|` +
	`[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}`)

func TestExamplesHoldNothingPrivate(t *testing.T) {
	for path := range publishedExamples(t) {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var text any
		if err := json.Unmarshal(raw, &text); err != nil {
			t.Fatal(err)
		}
		if found := private.FindString(string(raw)); found != "" {
			t.Errorf("%s holds %q, which is a path of a computer, an id or account data", path, found)
		}
		for _, one := range stringsOf(text) {
			if engine.NamesPerson(one) {
				t.Errorf("%s holds the e-mail address of a person", path)
			}
		}
	}
}

func stringsOf(value any) []string {
	switch v := value.(type) {
	case string:
		return []string{v}
	case []any:
		out := []string{}
		for _, one := range v {
			out = append(out, stringsOf(one)...)
		}
		return out
	case map[string]any:
		out := []string{}
		for _, one := range v {
			out = append(out, stringsOf(one)...)
		}
		return out
	}
	return nil
}

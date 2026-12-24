package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/inputs"
	"github.com/versatile-sh/ai-tool-bench/internal/manifest"
	"github.com/versatile-sh/ai-tool-bench/sessions/graphify-lib/source"
)

type base struct {
	text  source.Text
	index source.Index
}

var (
	lock  sync.Mutex
	bases = map[string]base{}
)

func codeOf(t *testing.T, name string) base {
	t.Helper()
	if testing.Short() {
		t.Skip("needs pinned downloads")
	}
	lock.Lock()
	defer lock.Unlock()
	if one, ok := bases[name]; ok {
		return one
	}
	plan, err := manifest.Load(filepath.Join("..", "..", "cases", "graphify-code-questions"))
	if err != nil {
		t.Fatal(err)
	}
	in, ok := plan.Inputs.Get(name)
	if !ok {
		t.Fatalf("no input %s", name)
	}
	dir, err := inputs.Fetch(t.Context(), name, in)
	if err != nil {
		t.Fatal(err)
	}
	text, err := source.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	bases[name] = base{text, text.Index()}
	return bases[name]
}

func factsOf(t *testing.T, job string) Facts {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "graphify", job, "check", "facts.json"))
	if err != nil {
		t.Fatal(err)
	}
	var out Facts
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func right(got Judged) bool {
	return len(got.Missing) == 0 && len(got.Faults) == 0 && got.Ordered
}

type written struct {
	Job   string   `json:"job"`
	Right []string `json:"right"`
	Wrong []string `json:"wrong"`
}

func TestAFreeAnswerIsRightWhenItNamesWhatThePersonAskedFor(t *testing.T) {
	t.Parallel()
	raw, err := os.ReadFile(filepath.Join("testdata", "answers.json"))
	if err != nil {
		t.Fatal(err)
	}
	var all []written
	if err := json.Unmarshal(raw, &all); err != nil {
		t.Fatal(err)
	}
	kinds := map[string]bool{}
	for _, one := range all {
		facts := factsOf(t, one.Job)
		index := codeOf(t, facts.Repository).index
		if len(one.Right) >= 5 && len(one.Wrong) >= 5 {
			kinds[facts.Kind] = true
		}
		for _, answer := range one.Right {
			if got := decide(facts, index, answer); !right(got) {
				t.Errorf("%s refuses a right answer: %+v\n%s", one.Job, got, answer)
			}
		}
		for _, answer := range one.Wrong {
			if right(decide(facts, index, answer)) {
				t.Errorf("%s accepts a wrong answer:\n%s", one.Job, answer)
			}
		}
	}
	for _, kind := range []string{"callers", "breaks", "path"} {
		if !kinds[kind] {
			t.Errorf("no job of the kind %s has five right and five wrong answers", kind)
		}
	}
}

func TestOnlyTheFilesThatAToolInstallsMayChange(t *testing.T) {
	t.Parallel()
	before, after := t.TempDir(), t.TempDir()
	for _, dir := range []string{before, after} {
		for _, name := range []string{"AGENTS.md", "CLAUDE.md", "main.go", "other.go"} {
			if err := os.WriteFile(filepath.Join(dir, name), []byte(name), 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}
	for _, name := range []string{"AGENTS.md", "CLAUDE.md", "main.go"} {
		if err := os.WriteFile(filepath.Join(after, name), []byte("changed"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if got, err := touched(before, after); err != nil || len(got) != 1 || got[0] != "main.go" {
		t.Errorf("%v %v", got, err)
	}
}

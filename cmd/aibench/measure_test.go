package main

import (
	"bytes"
	"cmp"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/manifest"
	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

func TestADraftIsLeftOutUntilItIsMeasured(t *testing.T) {
	declared := []manifest.Case{{ID: "a"}, {ID: "b", Draft: true}, {ID: "c"}}
	all, chosen, err := pick(declared, nil)
	if err != nil || len(all) != 2 || all[0].ID != "a" || all[1].ID != "c" || len(chosen) != 2 {
		t.Errorf("got %+v, %+v, %v", all, chosen, err)
	}
	all, chosen, err = pick(declared, []string{"c"})
	if err != nil || len(all) != 2 || len(chosen) != 1 || chosen[0].ID != "c" {
		t.Errorf("got %+v, %+v, %v", all, chosen, err)
	}
	for id, want := range map[string]string{"b": "is a draft", "d": "there is no case"} {
		if _, _, err := pick(declared, []string{id}); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v, want %q", id, err, want)
		}
	}
}

func TestOneCaseIsMeasuredAndTheOthersComeFromTheirPublishedResults(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "results"), 0o755); err != nil {
		t.Fatal(err)
	}
	all := []manifest.Case{{ID: "a"}, {ID: "b"}, {ID: "c"}}
	now := []result.Result{{ID: "b", Title: "new"}}
	for _, id := range []string{"a", "b"} {
		if err := os.WriteFile(filepath.Join(root, "results", id+".json"), []byte(`{"id":"`+id+`","title":"old"}`), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if _, missing, err := withPublished(root, all, now); err != nil || missing != "c" {
		t.Errorf("got %q, %v", missing, err)
	}
	got, missing, err := withPublished(root, all[:2], now)
	if err != nil || missing != "" || len(got) != 2 || got[0].Title != "old" || got[1].Title != "new" {
		t.Errorf("got %+v, %q, %v", got, missing, err)
	}
}

func TestMeasuringAgainKeepsTheShownSessionsOfARecording(t *testing.T) {
	root := t.TempDir()
	recorded, executed := manifest.Case{ID: "a"}, manifest.Case{ID: "b"}
	recorded.Source.Evidence, executed.Source.Evidence = manifest.Recorded, manifest.Executed
	for _, name := range []string{"a/sessions.json", "a/old.txt", "b/sessions.json"} {
		file := filepath.Join(root, "results/evidence", name)
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	want := []string{"results/evidence/a/old.txt", "results/evidence/b/sessions.json"}
	for _, everything := range []bool{true, false} {
		got, err := leftovers(root, published{}, []manifest.Case{recorded, executed}, everything)
		if err != nil || !slices.Equal(got, want) {
			t.Errorf("everything %t: left over are %q, %v, want %q", everything, got, err, want)
		}
	}
}

func TestMeasuringAgainKeepsTheOtherWaysToCountARecording(t *testing.T) {
	root := t.TempDir()
	recorded, executed := manifest.Case{ID: "a"}, manifest.Case{ID: "b"}
	recorded.Source.Evidence, executed.Source.Evidence = manifest.Recorded, manifest.Executed
	if err := os.MkdirAll(filepath.Join(root, waysFolder), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"a.json", "b.json", "gone.json"} {
		if err := os.WriteFile(filepath.Join(root, waysFolder, name), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	want := []string{"results/ways/b.json", "results/ways/gone.json"}
	if got, err := leftovers(root, published{}, []manifest.Case{recorded, executed}, true); err != nil || !slices.Equal(got, want) {
		t.Errorf("left over are %q, %v, want %q", got, err, want)
	}
}

func TestACaseThatCountsNowhereIsInNoSum(t *testing.T) {
	files, err := filepath.Glob("../../results/*.json")
	if err != nil {
		t.Fatal(err)
	}
	var all []result.Result
	for _, file := range files {
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		var one result.Result
		if name := filepath.Base(file); name == "index.json" || name == "best.json" {
			continue
		}
		if err := json.Unmarshal(raw, &one); err != nil {
			t.Fatal(err)
		}
		if one.Apart != "" {
			continue
		}
		all = append(all, one)
	}
	sums := func() published {
		out := published{}
		if err := out.summarize("../..", all); err != nil {
			t.Fatal(err)
		}
		return out
	}
	before, at := sums(), slices.IndexFunc(all, func(r result.Result) bool { return r.ID == "graphify-sessions" })
	all[at].Apart = "it is there twice"
	after := sums()
	for name, text := range before {
		if bytes.Equal(text, after[name]) {
			t.Errorf("%s still counts it", name)
		}
	}
	var index result.Index
	if err := json.Unmarshal(after["results/index.json"], &index); err != nil {
		t.Fatal(err)
	}
	if len(before) != 6 || len(index.Cases) != len(all)-1 || slices.ContainsFunc(index.Cases, func(c result.IndexCase) bool { return c.ID == all[at].ID }) {
		t.Errorf("%d files, %d of %d cases in the index", len(before), len(index.Cases), len(all))
	}
}

func TestAProgramThatIsNotPublicYetIsNotMeasuredByVerify(t *testing.T) {
	root := filepath.Join("..", "..")
	c, err := manifest.Load(filepath.Join(root, "cases", "flavors-page"))
	if err != nil {
		t.Fatal(err)
	}
	c.PublicWith = cmp.Or(c.PublicWith, "a later release")
	got, evidence, err := measured(t.Context(), root, c, true)
	if err != nil || got.ID != c.ID || len(got.Items) != len(c.Items) || len(evidence) == 0 {
		t.Fatal(got.ID, len(got.Items), len(evidence), err)
	}
}

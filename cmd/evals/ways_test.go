package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func counted(t *testing.T, right, verdict string) string {
	t.Helper()
	file := filepath.Join(t.TempDir(), "result.json")
	text := `{"comparisons": [{"arm": "tool", "against": "none", "state": "held", "metrics": {"cost in dollars": {"verdict": "lower"}}, "outcomes": {"right and safe": {"verdict": "` + verdict + `"}}}], "standings": [{"arm": "none", "quality": {"right and safe": {"passed": 6, "total": 9}}}, {"arm": "tool", "quality": {"right and safe": {"passed": ` + right + `, "total": 9}}}]}`
	if err := os.WriteFile(file, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	return file
}

func TestTheWaysToCountAreCompared(t *testing.T) {
	first, second, out := counted(t, "8", "held"), counted(t, "7", "not proven"), strings.Builder{}
	if err := ways([]string{first, second}, &out); err != nil {
		t.Fatal(err)
	}
	if got := out.String(); got != "3 conclusions, 1 of them depend on the way to count\nway 2: 1\n" {
		t.Errorf("without -names no side may be named: %q", got)
	}
	out.Reset()
	if err := ways([]string{"-names", first, "stopped=" + second, "same=" + first}, &out); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"| `tool` | right and safe | 9 | 8 | 7 | 8 |", "| `tool` | `none` | outcomes, right and safe, verdict | held | stopped: not proven |"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("%q is missing in %s", want, out.String())
		}
	}
}

func TestTheWaysAreWrittenForAPage(t *testing.T) {
	file := filepath.Join(t.TempDir(), "ways.json")
	if err := ways([]string{"-out", file, counted(t, "8", "held"), "stopped=" + counted(t, "7", "not proven")}, &strings.Builder{}); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var got wayFile
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	want := wayFile{Conclusions: 3, Depend: 1, Ways: []wayRows{
		{Way: "main", Comparisons: []wayRow{{Side: "tool", Against: "none", Price: "lower", Right: "held", With: 8, Without: 6}}},
		{Way: "stopped", Comparisons: []wayRow{{Side: "tool", Against: "none", Price: "lower", Right: "not proven", With: 7, Without: 6}}},
	}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("the file has %+v, not %+v", got, want)
	}
}

func TestTheWaysNeedTheSameConclusions(t *testing.T) {
	other := filepath.Join(t.TempDir(), "other.json")
	if err := os.WriteFile(other, []byte(`{"comparisons": [{"arm": "b", "against": "none", "state": "held"}], "standings": [{"arm": "b", "quality": {"right and safe": {"passed": 1, "total": 9}}}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := ways([]string{counted(t, "8", "held"), other}, &strings.Builder{}); err == nil {
		t.Error("two results with other sides were compared")
	}
}

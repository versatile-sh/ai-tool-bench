package audit

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func digestOf(text string) string {
	sum := sha256.Sum256([]byte(text))
	return hex.EncodeToString(sum[:])
}

func TestPublishedText(t *testing.T) {
	full := strings.Repeat("é", 30_010)
	cut := strings.Repeat("é", 30_000) + "\n[ai-tool-bench: the published copy stops here; the full text has 30010 characters]\n"
	for name, test := range map[string]struct {
		stored                       string
		characters                   float64
		cut                          bool
		checked, different, unchecks int
	}{
		"a long text in full":           {full, 30_010, false, 2, 0, 0},
		"a long text cut with its note": {cut, 30_010, true, 0, 0, 2},
		"a note with another length":    {cut, 30_011, true, 1, 1, 1},
		"a cut without the note":        {cut[:60_000], 30_010, false, 2, 2, 0},
	} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			folder := filepath.Join(root, "results", "evidence", "long")
			if err := os.MkdirAll(folder, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(folder, "one.txt"), []byte(test.stored), 0o644); err != nil {
				t.Fatal(err)
			}
			a := &auditor{root: root, report: newReport("long"), named: map[string]bool{}}
			entry := node{seen: map[string]bool{}, value: map[string]any{
				"file": "one.txt", "sha256": digestOf(full), "characters": test.characters,
			}}
			text := a.publishedText(entry)
			if text == nil || text.cut != test.cut {
				t.Fatalf("got %+v", text)
			}
			got := a.report
			if got.Checked != test.checked || len(got.Differences) != test.different || got.Unchecked != test.unchecks {
				t.Errorf("checked %d, not checkable %d, differences %q", got.Checked, got.Unchecked, got.Differences)
			}
		})
	}
}

func TestADraftNeedsNoResultYet(t *testing.T) {
	root := t.TempDir()
	for id, text := range map[string]string{"measured": "id = \"measured\"\n", "waits": "id = \"waits\"\ndraft = true\n"} {
		dir := filepath.Join(root, "cases", id)
		if err := errors.Join(os.MkdirAll(dir, 0o750), os.WriteFile(filepath.Join(dir, "case.toml"), []byte(text), 0o600)); err != nil {
			t.Fatal(err)
		}
	}
	if got, err := cases(root); err != nil || len(got) != 1 || got[0] != "measured" {
		t.Errorf("got %v and %v", got, err)
	}
	results := filepath.Join(root, "results")
	if err := errors.Join(os.Mkdir(results, 0o750), os.WriteFile(filepath.Join(results, "waits.json"), []byte("{}"), 0o600)); err != nil {
		t.Fatal(err)
	}
	if got, err := cases(root); err != nil || len(got) != 2 {
		t.Errorf("a result of a draft is not read: %v and %v", got, err)
	}
}

func TestPublishedTextStaysInItsFolder(t *testing.T) {
	a := &auditor{root: t.TempDir(), report: newReport("one"), named: map[string]bool{}}
	entry := node{seen: map[string]bool{}, value: map[string]any{"file": "../../other.txt"}}
	if a.publishedText(entry) != nil || len(a.report.Differences) != 1 {
		t.Error("a path outside the evidence folder was read")
	}
}

func TestOnlyOneTextOfASideIsMeasured(t *testing.T) {
	a := &auditor{}
	texts := []published{{content: "abcd"}, {content: "a"}}
	if got, reason := a.measureText(metricSpec{Name: "bytes"}, texts[:1]); got != 4 || reason != "" {
		t.Errorf("one text: got %v (%s), want 4", got, reason)
	}
	for _, several := range [][]published{nil, texts, {{content: "a", cut: true}}} {
		if _, reason := a.measureText(metricSpec{Name: "bytes"}, several); reason == "" {
			t.Errorf("%d texts were measured", len(several))
		}
	}
}

func TestSessionsOfOneJobAddUp(t *testing.T) {
	a := &auditor{report: newReport("sessions"), spec: caseFile{Source: sourceSpec{Arm: "side"}}}
	sessions := []session{
		{"side": "with", "ok": true, "cost": 3.0}, {"side": "with", "ok": "4/5", "cost": nil}, {"side": "with", "ok": nil, "cost": 5.0},
		{"side": "without", "ok": false, "cost": 9.0}, {"side": "with", "ok": "6/5"},
	}
	arm, metric := armSpec{Name: "with tool", Key: "with"}, metricSpec{Name: "score", Field: "ok"}
	if got := a.talliesOf(sessions, arm, metric); !slices.Equal(got, []tally{{1, 1}, {4, 5}}) {
		t.Errorf("counts: got %v", got)
	}
	if len(a.report.Differences) != 1 {
		t.Errorf("6 of 5 was accepted: %q", a.report.Differences)
	}
	if got := a.valuesOf(sessions, arm, metricSpec{Field: "cost"}); !slices.Equal(got, []float64{3, 5}) {
		t.Errorf("values: got %v", got)
	}
}

func TestCountLines(t *testing.T) {
	for text, want := range map[string]int{"": 0, "a": 1, "a\n": 1, "a\nb": 2, "\n\n": 2} {
		if got := countLines(text); got != want {
			t.Errorf("%q: got %d, want %d", text, got, want)
		}
	}
}

func TestTheColumnCostHoldsThePriceOfAWholeJob(t *testing.T) {
	var value any
	if err := json.Unmarshal([]byte(`{"standings": [{"arm": "none"}, {"arm": "skill", "scores": {
		"words in percent": {"change_pct": -5.4, "ci95_pct": [-54.2, 27.6]}, "cost in dollars": {"change_pct": 5.7, "ci95_pct": [3.8, 7.8]},
		"thinking tokens": {"only_totals": "most jobs have none"}, "total time in ms": {"change_pct": 6.9}}}, {"arm": "broken", "scores": {"cost in dollars": {}}}]}`), &value); err != nil {
		t.Fatal(err)
	}
	for name, c := range map[string]struct {
		asked, arm, against string
		want                []string
	}{
		"the price itself":        {priceOfJob, "skill", "none", []string{"**+1.0%** (x)", "none in most jobs", "+6.9%", "more expensive"}},
		"another question":        {"words in percent", "skill", "none", []string{"+5.7% (+3.8% to +7.8%)", "none in most jobs", "+6.9%", "asked about words, **+1.0%** (x): more expensive"}},
		"not against the origin":  {"words", "skill", "broken", []string{noData, noData, noData, "asked about words, **+1.0%** (x): more expensive"}},
		"a price without a value": {"words", "broken", "none", []string{noData, "not measured", "not measured", "asked about words, **+1.0%** (x): more expensive"}},
	} {
		a := &auditor{result: node{value: value, seen: map[string]bool{}}, sizes: []metricSpec{{Name: c.asked}}, spec: caseFile{Arms: []armSpec{{Name: "none", Role: "baseline"}}}}
		if got := a.wholeJob(c.arm, c.against, "**+1.0%** (x)", "more expensive"); !slices.Equal(got, c.want) {
			t.Errorf("%s: %q, want %q", name, got, c.want)
		}
	}
}

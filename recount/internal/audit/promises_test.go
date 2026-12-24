package audit

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const promisedResult = `{
"promises": [
	{"name": "exit", "arm": "tool", "check": "exit-code", "passed": 1, "total": 2, "broken": ["two"]},
	{"name": "rest", "arm": "tool", "check": "brought-back", "pattern": "tool recall [0-9a-f]+", "passed": 1, "total": 1, "broken": []},
	{"name": "long", "arm": "tool", "check": "not-longer", "groups": ["none"], "passed": 0, "total": 0, "broken": []}
],
"quality": {"exit": {"passed": 1, "total": 2, "promise": true, "pct": 50}, "rest": {"passed": 1, "total": 1, "promise": true, "pct": 100}},
"outcomes": {
	"exit": {"reference": {"passed": 2, "total": 2, "promise": true, "pct": 100}, "candidate": {"passed": 1, "total": 2, "promise": true, "pct": 50},
		"difference_points": -50, "margin_points": 0, "better": 0, "worse": 1, "equal": 1, "verdict": "worse"},
	"rest": {"reference": {"passed": 1, "total": 1, "promise": true, "pct": 100}, "candidate": {"passed": 1, "total": 1, "promise": true, "pct": 100},
		"difference_points": 0, "margin_points": 0, "better": 0, "worse": 0, "equal": 1, "verdict": "held"}
},
"items": [
	{"id": "one", "exit_codes": {"raw": 0, "tool": 0}, "hook_answers": {"tool": "tool find a"}, "metrics": {"bytes": {"raw": 8, "tool": 23}},
		"promises": {"exit": true, "rest": true}, "returned": {"rest": {"file": "one.returned-1.txt", "characters": 4, "sha256": "BACK"}}},
	{"id": "two", "exit_codes": {"raw": 0, "tool": 4}, "hook_answers": {"tool": "tool find b"}, "metrics": {"bytes": {"raw": 6, "tool": null}}, "promises": {"exit": false}},
	{"id": "three", "exit_codes": {"raw": 0, "tool": 0}, "hook_answers": {"tool": ""}, "metrics": {"bytes": {"raw": 0, "tool": 0}}}
]}`

const returnedText = "two\n"

func auditPromises(t *testing.T, replace ...string) *auditor {
	t.Helper()
	root := t.TempDir()
	folder := filepath.Join(root, "results", "evidence", "promised")
	if err := os.MkdirAll(folder, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(folder, "one.returned-1.txt"), []byte(returnedText), 0o644); err != nil {
		t.Fatal(err)
	}
	content := strings.NewReplacer(append(replace, "BACK", fmt.Sprintf("%x", sha256.Sum256([]byte(returnedText))))...).Replace(promisedResult)
	var value map[string]any
	if err := json.Unmarshal([]byte(content), &value); err != nil {
		t.Fatal(err)
	}
	declared := []map[string]any{}
	for _, promise := range value["promises"].([]any) {
		declared = append(declared, map[string]any{"name": promise.(map[string]any)["name"]})
	}
	a := &auditor{
		root: root, report: newReport("promised"), named: map[string]bool{}, result: node{value: value, seen: map[string]bool{}},
		raw: map[string]any{"promises": declared}, arms: []armSpec{{Name: "raw"}, {Name: "tool", Hook: "tool rewrite"}},
		sizes: []metricSpec{{Name: "bytes"}},
		spec: caseFile{Arms: []armSpec{{Name: "raw", Role: "baseline"}, {Name: "tool"}}, Promises: []promiseSpec{
			{Name: "exit", Arm: "tool", Check: "exit-code"},
			{Name: "rest", Arm: "tool", Check: "brought-back", Pattern: "tool recall [0-9a-f]+"},
			{Name: "long", Arm: "tool", Check: "not-longer", Groups: []string{"none"}},
		}},
	}
	outputs := map[string][2]string{"one": {"one\ntwo\n", "one\ntool recall 1f2e3d\n"}, "two": {"three\n", "three"}, "three": {"", ""}}
	for _, entry := range a.result.at("items").list() {
		id := entry.at("id").text()
		texts := map[string][]published{"raw": {{content: outputs[id][0]}}, "tool": {{content: outputs[id][1]}}}
		read := item{exit: map[string]*float64{}, values: map[string]map[string]*float64{"bytes": {}}}
		for _, arm := range a.arms {
			read.exit[arm.Name] = entry.at("exit_codes", arm.Name).number()
		}
		a.measureItem(entry, texts, read.values)
		if err := a.judgePromises(entry, `^(\w+)$`, texts, &read); err != nil {
			t.Fatal(err)
		}
		a.items = append(a.items, read)
	}
	a.promises()
	a.promiseStandings(a.result.at("quality"), "tool")
	broken, asked := a.promiseOutcomes(a.result.at("outcomes"), "tool", "raw")
	if broken != 1 || asked != 2 {
		t.Errorf("%d of %d promises broken", broken, asked)
	}
	return a
}

func TestPromisesAreJudgedFromTheTexts(t *testing.T) {
	a := auditPromises(t)
	if len(a.report.Differences) != 0 || a.report.Unchecked != 0 {
		t.Errorf("differences %q, %d unchecked", a.report.Differences, a.report.Unchecked)
	}
	if got := a.promisesKept("tool"); got != "promises kept: 1 of 2" {
		t.Error(got)
	}
	if a.promisesKept("raw") != "" {
		t.Error("the original has no promises")
	}
	if pairs := a.pairs("bytes", "tool", "raw", nil); len(pairs) != 1 {
		t.Errorf("%d usable pairs", len(pairs))
	}
	for name, change := range map[string][]string{
		"an answer":            {`"exit": true, "rest": true`, `"exit": true, "rest": false`},
		"a promise not asked":  {`"promises": {"exit": false}`, `"promises": {"exit": false, "long": true}`},
		"a count":              {`"passed": 1, "total": 2, "broken"`, `"passed": 2, "total": 2, "broken"`},
		"a broken item":        {`["two"]`, `["one"]`},
		"a standing":           {`"quality": {"exit": {"passed": 1`, `"quality": {"exit": {"passed": 2`},
		"a verdict":            {`"verdict": "worse"`, `"verdict": "held"`},
		"a promise mark":       {`"quality": {"exit": {"passed": 1, "total": 2, "promise": true`, `"quality": {"exit": {"passed": 1, "total": 2, "promise": false`},
		"a failed command":     {`"tool": null`, `"tool": 5`},
		"the name of a text":   {`"characters": 4`, `"characters": 5`},
		"an outcome not asked": {`"outcomes": {`, `"outcomes": {"long": {"passed": 1},`},
	} {
		if a := auditPromises(t, change...); len(a.report.Differences) != 1 {
			t.Errorf("%s: differences %q", name, a.report.Differences)
		}
	}
}

func TestTheSentenceCountsBrokenPromises(t *testing.T) {
	missing := []check{{name: information, word: worse, counted: true}}
	places := []check{{name: "right places", word: worse, counted: true, answers: &versus{worse: 3}}}
	for _, test := range []struct {
		state            string
		checks           []check
		broken, promised int
		want             string
	}{
		{"saves-quality-held", nil, 1, 2, "shorter output in most examples, but 1 of 2 promises was broken"},
		{"saves-quality-held", nil, 0, 2, "shorter output in most examples, and quality held"},
		{"saves-quality-lost", missing, 2, 7, "shorter output in most examples, but information is missing and 2 of 7 promises were broken"},
		{"saves-quality-not-proven", nil, 2, 7, "shorter output in most examples, but quality is not proven and 2 of 7 promises were broken"},
		{"saves-quality-not-measured", nil, 0, 2, "shorter output in most examples, but quality was not measured"},
		{"saves-quality-not-measured", nil, 2, 7, "shorter output in most examples, but quality was not measured and 2 of 7 promises were broken"},
		{"costs-more", nil, 2, 7, "shorter output in most examples and 2 of 7 promises were broken"},
		{"saves-quality-lost", places, 0, 0, "shorter output in most examples, but it misses 3 right places that the other side shows"},
	} {
		shown := &shownVerdict{state: test.state, says: "shorter output", checks: test.checks, broken: test.broken, promised: test.promised}
		if got := shown.sentence(); got != test.want {
			t.Errorf("got %q, want %q", got, test.want)
		}
	}
}

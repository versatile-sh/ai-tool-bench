package audit

import (
	"encoding/json"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/recount/internal/stats"
)

const answersEntry = `{
	"answers": [{"file": ["a.go"], "line": ["2", "3"]}, {"file": ["b.go"], "line": ["7"]}, {"file": ["c.go"], "line": ["1"]}],
	"answers_shown": {"right places": {"wanted": 3, "plain": 2, "tool": 1}},
	"answers_shared": {"right places": {"tool vs plain": 0}},
	"outcome": {
		"reference": {"passed": 2, "total": 3, "pct": 66.7}, "candidate": {"passed": 1, "total": 3, "pct": 33.3},
		"difference_points": -33.3, "margin_points": 0, "better": 1, "worse": 2, "equal": 0, "verdict": "worse"
	}
}`

func auditAnswers(t *testing.T, change func(map[string]any)) *auditor {
	t.Helper()
	var value map[string]any
	if err := json.Unmarshal([]byte(answersEntry), &value); err != nil {
		t.Fatal(err)
	}
	change(value)
	entry := node{value: value, seen: map[string]bool{}}
	a := &auditor{report: newReport("search"), arms: []armSpec{{Name: "plain"}, {Name: "tool"}}, spec: caseFile{
		AnswerChecks: []answerCheck{{"right places", []string{`{file}:{line}\b`}}, {"names", []string{`{name}`}}},
		Comparisons:  []comparisonSpec{{Arm: "tool", Against: "plain"}},
	}}
	declared := []any{
		map[string]any{"file": "a.go", "line": []any{"2", "3"}}, map[string]any{"file": "b.go", "line": "7"}, map[string]any{"file": "c.go", "line": "1"},
	}
	texts := map[string][]published{
		"plain": {{content: "a.go:3: call()\nb.go:7: call()\nc.go:12: call()\n"}}, "tool": {{content: "c.go:1"}},
	}
	read := item{}
	if err := a.countAnswers(entry, declared, texts, &read); err != nil {
		t.Fatal(err)
	}
	a.items = []item{read, {}}
	a.information(entry.at("outcome"), "right places", "tool", "plain")
	return a
}

func TestAnswersAreCountedFromTheTexts(t *testing.T) {
	a := auditAnswers(t, func(map[string]any) {})
	if len(a.report.Differences) != 0 || a.report.Unchecked != 0 {
		t.Errorf("differences %q, %d unchecked", a.report.Differences, a.report.Unchecked)
	}
	if !a.items[0].hasOutcome("right places", "tool", "plain") || a.items[0].hasOutcome("names", "tool", "plain") || a.items[1].hasOutcome("right places", "tool", "plain") {
		t.Error("an item without an answer for a check is an unchecked item")
	}
	if _, ok := a.factsVersus("right places", "tool", "plain", func(item item) bool { return item.answers == nil }); ok {
		t.Error("a group without answers has no count")
	}
	for name, change := range map[string]func(map[string]any){
		"a count": func(v map[string]any) {
			v["answers_shown"].(map[string]any)["right places"].(map[string]any)["tool"] = 2.0
		},
		"a shared count": func(v map[string]any) {
			v["answers_shared"].(map[string]any)["right places"].(map[string]any)["tool vs plain"] = 1.0
		},
		"an answer":     func(v map[string]any) { v["answers"].([]any)[1].(map[string]any)["line"] = []any{"8"} },
		"a verdict":     func(v map[string]any) { v["outcome"].(map[string]any)["verdict"] = "held" },
		"a hidden side": func(v map[string]any) { v["outcome"].(map[string]any)["worse"] = 1.0 },
	} {
		if a := auditAnswers(t, change); len(a.report.Differences) != 1 {
			t.Errorf("%s: differences %q", name, a.report.Differences)
		}
	}
}

func TestTheSentenceNamesTheMissingAnswers(t *testing.T) {
	shown := &shownVerdict{state: "saves-quality-lost", says: "shorter output", summary: stats.Summary{}, checks: []check{
		{name: "right places", word: worse, counted: true, answers: &versus{better: 40, worse: 3}},
	}}
	want := "shorter output in most examples, but it misses 3 right places that the other side shows and shows 40 others"
	if got := shown.sentence(); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

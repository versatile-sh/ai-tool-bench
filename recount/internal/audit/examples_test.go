package audit

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const pricedJobs = `{"comparisons": [{"arm": "tool", "against": "other", "metrics": {"cost in dollars": {"total_change_pct": 9}}},
 {"arm": "tool", "against": "no-tool", "metrics": {"cost in dollars": {"total_change_pct": 2}}}],
 "items": [{"id": "dear", "metrics": {"cost in dollars": {"no-tool": 1, "tool": 1.4}}}, {"id": "near", "metrics": {"cost in dollars": {"no-tool": 1, "tool": 1.0301}}},
  {"id": "cheap", "metrics": {"cost in dollars": {"no-tool": 2, "tool": 1.4}}}, {"id": "never judged", "metrics": {"cost in dollars": {"no-tool": 1, "tool": 0.1}}},
  {"id": "without a price", "metrics": {"cost in dollars": {"no-tool": null, "tool": 0.1}}}]}`

type shownFile struct {
	Case  string      `json:"case"`
	Tools []shownTool `json:"tools"`
}

func exampleOfThreeJobs(t *testing.T) (*auditor, *shownFile) {
	t.Helper()
	a := &auditor{root: t.TempDir(), report: newReport("one"), named: map[string]bool{}, result: node{seen: map[string]bool{}}}
	if err := json.Unmarshal([]byte(pricedJobs), &a.result.value); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(`{"dear": {"prompt": "Why?"}, "near": {"prompt": "Why?"}, "cheap": {"requests": [{"id": "x", "text": "No."}, {"id": "y", "text": "Why?"}]}}`), &a.kept.asked); err != nil {
		t.Fatal(err)
	}
	side := func(job, arm string, run int) shownSession {
		return shownSession{Calls: []shownCall{{"Bash", "ls"}}, Answer: fmt.Sprint(job, arm, run), Tokens: recordedTokens{Output: run}, Price: float64(run), Passed: true, Correct: true}
	}
	for _, job := range []string{"dear", "near", "cheap", "never judged"} {
		for _, arm := range []string{"no-tool", "tool"} {
			for run := 3; run > 0; run-- {
				one := side(job, arm, run)
				session := recordedSession{Task: job, Arm: arm, Run: run, SameTime: true, Reply: one.Answer, Tokens: one.Tokens}
				if job == "cheap" {
					session.Request.ID = "y"
				}
				row := map[string]any{"task": job, "arm": arm, "run": float64(run), "cost_usd": one.Price, "passed": true, "correct": true, "tool_calls": 1.0}
				if job == "never judged" || job == "cheap" && arm == "no-tool" && run == 1 {
					row["passed"] = nil
				}
				a.kept.sessions, a.kept.rows = append(a.kept.sessions, session), append(a.kept.rows, row)
			}
		}
	}
	folder := filepath.Join(a.root, "cases", "one", "proof", "near", "tool", "1.0")
	if err := os.MkdirAll(folder, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(folder, "changes.diff"), []byte("+ a\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	pair := func(as, job string, change float64, run int) shownPair {
		return shownPair{As: []string{as}, Job: job, Change: change, Run: run, Request: "Why?", Without: side(job, "no-tool", run), With: side(job, "tool", run)}
	}
	pairs := []shownPair{pair("typical", "near", 3.01, 1), pair("largest saving", "cheap", -30, 2), pair("largest loss", "dear", 40, 1)}
	pairs[0].With.Diff = "+ a\n"
	return a, &shownFile{"one", []shownTool{{Tool: "tool", Against: "no-tool", Total: 2, Pairs: pairs}}}
}

func saveExamples(t *testing.T, a *auditor, shown any) {
	t.Helper()
	raw, err := json.Marshal(shown)
	if err != nil {
		t.Fatal(err)
	}
	folder := filepath.Join(a.root, "results", "evidence", "one")
	if err := os.MkdirAll(folder, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(folder, examplesFile), raw, 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestTheShownSessionsAreThoseThatThePriceChooses(t *testing.T) {
	t.Parallel()
	for name, one := range map[string]struct {
		change func(shown *shownTool)
		wrong  []string
	}{
		"as it was":                       {func(*shownTool) {}, nil},
		"another total":                   {func(shown *shownTool) { shown.Total = 9 }, []string{"total_change_pct"}},
		"against another side":            {func(shown *shownTool) { shown.Against = "other" }, []string{"against"}},
		"a side that is not compared":     {func(shown *shownTool) { shown.Tool = "new" }, []string{"compares no price"}},
		"a nicer job":                     {func(shown *shownTool) { shown.Pairs[2].Job = "near" }, []string{"the jobs"}},
		"the loss is not shown":           {func(shown *shownTool) { shown.Pairs = shown.Pairs[:2] }, []string{"the jobs"}},
		"another name for a job":          {func(shown *shownTool) { shown.Pairs[1].As[0] = "typical" }, []string{"the jobs"}},
		"another change":                  {func(shown *shownTool) { shown.Pairs[0].Change = 3 }, []string{"change_pct"}},
		"a later run":                     {func(shown *shownTool) { shown.Pairs[2].Run = 9 }, []string{"dear: run", "no-tool: recording.json has no such session", "tool: recording.json has no such session"}},
		"another request":                 {func(shown *shownTool) { shown.Pairs[1].Request = "No." }, []string{"no-tool: request", "tool: request"}},
		"a shorter answer":                {func(shown *shownTool) { shown.Pairs[1].With.Answer = "Yes." }, []string{"answer"}},
		"fewer tokens":                    {func(shown *shownTool) { shown.Pairs[1].With.Tokens.Output-- }, []string{"tokens"}},
		"a lower price":                   {func(shown *shownTool) { shown.Pairs[1].With.Price /= 2 }, []string{"price_usd"}},
		"a wrong session called right":    {func(shown *shownTool) { shown.Pairs[1].Without.Correct = false }, []string{"correct"}},
		"a failed session called passed":  {func(shown *shownTool) { shown.Pairs[1].Without.Passed = false }, []string{"passed"}},
		"a call is left out":              {func(shown *shownTool) { shown.Pairs[1].Without.Calls = nil }, []string{"number of calls"}},
		"another change to the code":      {func(shown *shownTool) { shown.Pairs[0].With.Diff = "+ b\n" }, []string{"diff"}},
		"no change to the code is shown":  {func(shown *shownTool) { shown.Pairs[0].With.Diff = "" }, nil},
		"a change that nobody recorded":   {func(shown *shownTool) { shown.Pairs[1].With.Diff = "+ b\n" }, []string{"diff"}},
		"a change that is not withheld":   {func(shown *shownTool) { shown.Pairs[1].With.Withheld = "x" }, []string{"work_withheld"}},
		"a call with an address of a man": {func(shown *shownTool) { shown.Pairs[1].With.Calls[0].Call = "mail me@host.org" }, []string{holdsAnAddress}},
	} {
		a, shown := exampleOfThreeJobs(t)
		one.change(&shown.Tools[0])
		saveExamples(t, a, shown)
		if err := a.examples(); err != nil {
			t.Fatal(err)
		}
		differs(t, name, a.report, one.wrong...)
		if !a.named[examplesFile] {
			t.Errorf("%s: the file has no name", name)
		}
	}
}

func TestAFieldThatNobodyCountsAgainStopsTheExamples(t *testing.T) {
	t.Parallel()
	a, _ := exampleOfThreeJobs(t)
	if err := a.examples(); err != nil || len(a.named) > 0 {
		t.Errorf("a case without shown sessions: %v, %v", err, a.named)
	}
	saveExamples(t, a, map[string]any{"case": "one", "tools": []any{map[string]any{"tool": "tool", "seconds": 3}}})
	if err := a.examples(); err == nil || !strings.Contains(err.Error(), "seconds") {
		t.Errorf("%v", err)
	}
	saveExamples(t, a, shownFile{Case: "two"})
	if err := a.examples(); err != nil {
		t.Fatal(err)
	}
	differs(t, "the file of another case", a.report, "sessions.json: case")
}

func TestAJobWithTwoNamesIsShownOnce(t *testing.T) {
	t.Parallel()
	for name, one := range map[string]struct {
		changes []float64
		total   float64
		want    string
	}{
		"nobody saved":            {[]float64{8, 40}, 40, "1 typical+largest loss"},
		"nobody lost":             {[]float64{-8, -40, 0}, -1, "2 typical, 1 largest saving"},
		"two are equally near":    {[]float64{3, 1}, 2, "0 typical+largest loss"},
		"two saved the same most": {[]float64{5, -9, -9}, 5, "0 typical+largest loss, 1 largest saving"},
		"no job":                  {nil, 5, ""},
	} {
		jobs, got := []jobPrice{}, []string{}
		for i, change := range one.changes {
			jobs = append(jobs, jobPrice{fmt.Sprint(i), change, 1})
		}
		for _, job := range chosenByPrice(jobs, one.total) {
			got = append(got, job.id+" "+strings.Join(job.as, "+"))
		}
		if found := strings.Join(got, ", "); found != one.want || slices.Contains(got, "") {
			t.Errorf("%s: %q, want %q", name, found, one.want)
		}
	}
}

package audit

import (
	"encoding/json"
	"strings"
	"testing"
)

const lostText = `{"arm": "short", "against": "raw", "facts_kept": 1550, "facts_wanted": 1570, "facts_by_kind": {
 "link addresses": {"facts_kept": 556, "facts_wanted": 568}, "paragraph starts": {"facts_kept": 994, "facts_wanted": 1002}}}`

const cheaperJob = `{"title": "Work with a page", "harness": {"model": "claude-x", "tasks": "questions about a page"}, "comparisons": [{"arm": "short", "against": "raw",
 "per_right_result": {"cost": {"ci95_pct": [-50, -30]}, "time": {"ci95_pct": [-5, 5]}},
 "metrics": {"cost in dollars": {"geomean_change_pct": -40, "total_change_pct": -35, "ci95_pct": [-50, -30], "independent": 11, "verdict": "improves", "stress": {"robust": true}}}}]}`

const acceptable = `{"loss": {"words": "12 of 568 link addresses and 8 of 1,002 paragraph starts are missing", "parts": [
 {"kind": "link addresses", "lost": 12, "of": 568}, {"kind": "paragraph starts", "lost": 8, "of": 1002}]},
 "saving": {"test": "jobs", "metric": "cost in dollars", "change_pct": -40, "total_change_pct": -35, "ci95_pct": [-50, -30], "examples": 11, "jobs": "questions about a page",
 "title": "Work with a page"}}`

func parsed(t *testing.T, text string) node {
	t.Helper()
	var value any
	if err := json.Unmarshal([]byte(text), &value); err != nil {
		t.Fatal(err)
	}
	return node{value: value, seen: map[string]bool{}}
}

func TestALossIsAcceptedOnlyWithItsNameAndCheaperJobs(t *testing.T) {
	for name, one := range map[string]struct {
		text, jobs [2]string
		check      string
		second     string
		published  [2]string
		reason     string
		wrong      int
	}{
		"all of it":             {reason: "named-loss"},
		"a fact without a name": {text: [2]string{`"facts_kept": 1550`, `"facts_kept": 1549`}, reason: "no-quality", wrong: 1},
		"no kinds":              {text: [2]string{`"facts_by_kind"`, `"x"`}, reason: "no-quality", wrong: 1},
		"another check":         {check: "right answers", reason: "no-quality", wrong: 1},
		"two functions":         {second: "list a folder", reason: "no-quality", wrong: 1},
		"a first part":          {jobs: [2]string{`{"title"`, `{"first_part": true, "title"`}, reason: "no-quality", wrong: 1},
		"no lower price":        {jobs: [2]string{`"verdict": "improves"`, `"verdict": "not proven"`}, reason: "no-quality", wrong: 1},
		"one job decides":       {jobs: [2]string{`"robust": true`, `"robust": false`}, reason: "no-quality", wrong: 1},
		"another model":         {jobs: [2]string{`claude-x`, `x`}, reason: "no-quality", wrong: 1},
		"jobs without words":    {jobs: [2]string{`questions about a page`, ``}, reason: "no-quality", wrong: 1},
		"slower":                {jobs: [2]string{`{"ci95_pct": [-5, 5]}`, `{"verdict": "more per right result"}`}, reason: "no-quality", wrong: 1},
		"another count":         {published: [2]string{`"lost": 12`, `"lost": 11`}, reason: "named-loss", wrong: 1},
		"other words":           {published: [2]string{`12 of 568 link`, `few of the link`}, reason: "named-loss", wrong: 1},
		"a kind is left out":    {published: [2]string{`{"kind": "link addresses", "lost": 12, "of": 568}, `, ``}, reason: "named-loss", wrong: 1},
		"another saving":        {published: [2]string{`"change_pct": -40`, `"change_pct": -45`}, reason: "named-loss", wrong: 1},
		"another total":         {published: [2]string{`"total_change_pct": -35`, `"total_change_pct": -40`}, reason: "named-loss", wrong: 1},
		"another recording":     {published: [2]string{`Work with a page`, `Work`}, reason: "named-loss", wrong: 1},
		"other jobs":            {published: [2]string{`questions about a page`, `all jobs`}, reason: "named-loss", wrong: 1},
	} {
		arm := armSpec{Name: "short", Tool: &toolSpec{Name: "alpha", Version: "1"}}
		sides := []armSpec{{Name: "raw", Role: "baseline"}, arm}
		change := func(text string, by [2]string) node {
			if by[0] != "" && !strings.Contains(text, by[0]) {
				t.Fatalf("%s: %q is not there", name, by[0])
			}
			return parsed(t, strings.Replace(text, by[0], by[1], 1))
		}
		shown := &shownVerdict{entry: change(lostText, one.text), arm: "short", against: "raw", state: "saves-quality-lost", solid: true, checks: []check{{name: information, word: worse}}}
		if one.check != "" {
			shown.checks = append(shown.checks, check{name: one.check, word: notProven})
		}
		single := &auditor{spec: caseFile{Function: "read a page"}, report: newReport("page"), arms: sides, verdicts: []*shownVerdict{shown}}
		result := change(cheaperJob, one.jobs)
		whole := &auditor{report: newReport("jobs"), arms: sides, result: result, verdicts: []*shownVerdict{
			{entry: result.at("comparisons").list()[0], arm: "short", against: "raw", checks: []check{{name: "right", word: held}}},
		}}
		c := &candidate{audited: single, arm: arm, reference: "raw"}
		all := []*candidate{c}
		if one.second != "" {
			all = append(all, &candidate{audited: &auditor{spec: caseFile{Function: one.second}}, arm: arm})
		}
		c.decide([]*auditor{single, whole}, all)
		report := newReport("best")
		c.compareLoss(report, change(acceptable, one.published))
		if c.reason != one.reason || len(report.Differences) != one.wrong {
			t.Errorf("%s: got %s, %q", name, c.reason, report.Differences)
		}
	}
}

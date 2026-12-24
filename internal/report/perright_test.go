package report

import (
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

func TestWhatOneRightResultTakesNamesALossFirst(t *testing.T) {
	before, after, change := 20.0, 15.0, -25.0
	c := result.Comparison{Arm: "tool", Against: "plain", PerRightResult: result.Ordered[result.PerRight]{
		{Key: "cost", Value: result.PerRight{Reference: &before, Candidate: &after, ChangePct: &change, CI95Pct: &[2]float64{-30, -20}, Verdict: "less per right result"}},
		{Key: "time", Value: result.PerRight{Reference: &before, Verdict: "no right result"}},
	}}
	shown := func() string {
		p := &page{}
		p.perRight(result.Result{Comparisons: []result.Comparison{c}})
		return p.String()
	}
	if got := shown(); !strings.Contains(got, "| 20 | 15 | **-25.0%** | -30.0% to -20.0% | 0 | less per right result |") || !strings.Contains(got, "| 20 | no right result |") {
		t.Errorf("got %s", got)
	}
	c.Outcomes = result.Ordered[result.Quality]{outcome("job solved", result.QualityWorse, true)}
	if got := shown(); !strings.Contains(got, "| quality got worse (job solved); less per right result |") {
		t.Errorf("a loss is not named first: %s", got)
	}
	c.PerRightResult = nil
	if got := shown(); got != "" {
		t.Errorf("an empty section: %s", got)
	}
}

func TestAToolThatWasNeverUsedIsNamed(t *testing.T) {
	r := result.Result{Arms: []result.Arm{{Name: "tool", ToolRuns: &result.ToolRuns{Of: 32, Where: "w"}}}}
	if got := use(r, "tool"); !strings.HasPrefix(got, "Installed, never used: 0 of 32 runs") {
		t.Errorf("got %q", got)
	}
	r.Arms[0].ToolRuns.Used = 8
	if got := use(r, "tool"); !strings.HasPrefix(got, "8 of 32 runs used the tool") {
		t.Errorf("got %q", got)
	}
	if got := use(r, "plain"); got != "" {
		t.Errorf("a side without a count says %q", got)
	}
}

func TestTheJobsThatOnlyOneSideSolvedAreNamed(t *testing.T) {
	var r result.Result
	for id, passed := range map[string][2]int{"both": {1, 1}, "lost": {2, 0}, "gained": {0, 1}} {
		item := result.Item{ID: id}
		item.Outcomes.Set("job solved", result.Ordered[*result.Count]{
			{Key: "plain", Value: &result.Count{Passed: passed[0], Total: 2}}, {Key: "tool", Value: &result.Count{Passed: passed[1], Total: 2}},
		})
		r.Items = append(r.Items, item)
	}
	c := result.Comparison{Arm: "tool", Against: "plain", Outcomes: result.Ordered[result.Quality]{outcome("job solved", result.QualityHeld, true)}}
	if got := onlyOne(r, c); got != "only tool: 1 (gained); only plain: 1 (lost)" {
		t.Errorf("got %q", got)
	}
}

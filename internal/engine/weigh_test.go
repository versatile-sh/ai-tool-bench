package engine

import (
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/manifest"
	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

func wholeJob(id, family string, before, after float64, right int) result.Item {
	item := result.Item{ID: id, Family: family}
	for _, name := range []string{"cost in dollars", "time waiting for the model in ms"} {
		item.Metrics.Set(name, result.Ordered[*float64]{{Key: "alone", Value: &before}, {Key: "tool", Value: &after}})
	}
	item.Outcomes.Set("right", result.Ordered[*result.Count]{
		{Key: "alone", Value: &result.Count{Passed: 5, Total: 5}}, {Key: "tool", Value: &result.Count{Passed: right, Total: 5}},
	})
	return item
}

func TestOnlyAToolAgainstTheAgentAloneIsWeighed(t *testing.T) {
	bench := &Bench{Case: manifest.Case{
		Harness: result.Harness{Board: result.WholeJobs},
		Arms:    []result.Arm{{Name: "alone", Role: manifest.Baseline}, {Name: "tool", Role: "candidate"}, {Name: "nothing", Role: "control"}},
		Metrics: []result.Metric{{Name: "cost in dollars"}, {Name: "time waiting for the model in ms"}, {Name: "right", YesNo: true}},
	}}
	weighed := func(change func(*result.Result)) *result.Weighted {
		out := result.Result{
			Items:       []result.Item{wholeJob("a", "one", 2, 1, 5), wholeJob("b", "one", 2, 2, 5), wholeJob("c", "two", 2, 1, 5)},
			Comparisons: []result.Comparison{{Arm: "tool", Against: "alone"}, {Arm: "tool", Against: "nothing"}, {Arm: "nothing", Against: "alone"}},
		}
		change(&out)
		bench.weigh(&out)
		if out.Comparisons[1].Weighted != nil || out.Comparisons[2].Weighted != nil {
			t.Error("another comparison was weighed")
		}
		return out.Comparisons[0].Weighted
	}
	got := weighed(func(*result.Result) {})
	if got.Independent != 2 || *got.PricePct != -40.5 || *got.ChangePct != -22.9 || *got.AttemptsPct != 0 {
		t.Errorf("got %+v, %v, %v", got, *got.PricePct, *got.ChangePct)
	}
	outcome := func(verdict string, promise bool) func(*result.Result) {
		return func(r *result.Result) {
			q := result.Quality{Verdict: verdict}
			q.Candidate.Promise = promise
			r.Comparisons[0].Outcomes.Set("right", q)
		}
	}
	if got := weighed(outcome(result.QualityWorse, false)); got.Withheld != result.LosesQuality || got.ChangePct != nil {
		t.Errorf("a lost quality: %+v", got)
	}
	if got := weighed(outcome(result.QualityWorse, true)); got.ChangePct == nil {
		t.Errorf("a broken promise is no lost quality: %+v", got)
	}
	if got := weighed(func(r *result.Result) { r.Items[1].Outcomes = nil }); got.Withheld != result.PartMissing+"quality of b" {
		t.Errorf("a job without a check: %+v", got)
	}
	bench.Metrics = []result.Metric{bench.Metrics[0], bench.Metrics[2]}
	if got := weighed(func(*result.Result) {}); got.Withheld != result.PartMissing+"time" {
		t.Errorf("a case without time: %+v", got)
	}
	bench.Harness.Board = "Command output"
	if got := weighed(func(*result.Result) {}); got != nil {
		t.Errorf("single pieces were weighed: %+v", got)
	}
}

package engine

import (
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/manifest"
	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

func TestOneRightResultTakesAllKindsOfTokensOfAWholeJob(t *testing.T) {
	bench := &Bench{Case: manifest.Case{Harness: result.Harness{Board: result.WholeJobs}}}
	item := result.Item{ID: "a"}
	for i, name := range tokenKind {
		bench.Metrics = append(bench.Metrics, result.Metric{Name: name})
		before, after := float64(i+1), float64(2*(i+1))
		item.Metrics.Set(name, result.Ordered[*float64]{{Key: "plain", Value: &before}, {Key: "tool", Value: &after}})
	}
	bench.Metrics = append(bench.Metrics, result.Metric{Name: "job solved", YesNo: true})
	item.Outcomes.Set("job solved", result.Ordered[*result.Count]{
		{Key: "plain", Value: &result.Count{Passed: 5, Total: 5}}, {Key: "tool", Value: &result.Count{Passed: 4, Total: 5}},
	})
	pair := manifest.Pair{Arm: "tool", Against: "plain"}
	got, known := bench.perRight([]result.Item{item}, pair).Get("tokens")
	if !known || *got.Reference != 10 || *got.Candidate != 25 || *got.ChangePct != 150 {
		t.Errorf("got %+v", got)
	}
	item.Means.Set("output tokens", result.Ordered[*float64]{{Key: "plain", Value: got.Reference}, {Key: "tool", Value: got.Reference}})
	if got, _ := bench.perRight([]result.Item{item}, pair).Get("tokens"); *got.Reference != 16 {
		t.Errorf("the mean of the runs was not used: %+v", got)
	}
	bench.Metrics = bench.Metrics[1:]
	if got := bench.perRight([]result.Item{item}, pair); got != nil {
		t.Errorf("a part of the tokens became a number: %+v", got)
	}
	bench.Harness.Board = "Command output"
	bench.Metrics = append(bench.Metrics, result.Metric{Name: "all tokens"})
	if got := bench.perRight([]result.Item{item}, pair); got != nil {
		t.Errorf("a single piece has a right result: %+v", got)
	}
}

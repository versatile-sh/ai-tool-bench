package stats

import (
	"math"
	"math/rand/v2"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

func seen(t *testing.T, values []float64, better string, level float64) float64 {
	t.Helper()
	shift, possible := visible(values, better, stillLogs(0), level)
	if !possible {
		t.Fatalf("%v cannot prove anything at %v", values, level)
	}
	return percent(math.Exp(shift))
}

func TestTheSmallestVisibleSavingFollowsTheDirectionAndTheNoise(t *testing.T) {
	logs := []float64{-0.9, -0.5, -0.4, -0.2, 0.1, 0.3, 0.35, 0.6}
	quiet, opposite := make([]float64, len(logs)), make([]float64, len(logs))
	for i, v := range logs {
		quiet[i], opposite[i] = v/10, -v
	}
	lower, less, up := seen(t, logs, "lower", significant), seen(t, quiet, "lower", significant), seen(t, opposite, higher, significant)
	if lower >= less || less >= 0 {
		t.Errorf("less noise shows smaller savings: %v and %v", lower, less)
	}
	if back := percent(100 / (100 + lower)); !near(back, up, 0.5) {
		t.Errorf("higher is better: got %v want %v", up, back)
	}
	if got := seen(t, []float64{-0.5, -0.5, -0.5, -0.5, -0.5, -0.5}, "lower", significant); got != 0 {
		t.Errorf("without noise: got %v", got)
	}
}

func TestNothingIsVisibleBelowSixItems(t *testing.T) {
	pairs := changed([]float64{-28, -29, -39, -39, -40})
	if got := Visible(pairs, "lower", 0, significant); got != nil {
		t.Errorf("five items: got %v", *got)
	}
	if got := Visible(changed(allBetter), "lower", 0, significant); got == nil || *got >= 0 {
		t.Errorf("six items: got %v", got)
	}
}

func TestMoreQuestionsHideMoreSavings(t *testing.T) {
	logs := []float64{-0.9, -0.5, -0.4, -0.35, -0.2, -0.1, 0, 0.1, 0.2, 0.3, 0.35, 0.6, 0.8}
	one, three, twenty := seen(t, logs, "lower", significant), seen(t, logs, "lower", significant/3), seen(t, logs, "lower", significant/20)
	if one <= three || three <= twenty {
		t.Errorf("one question, three and twenty: %v, %v, %v", one, three, twenty)
	}
}

func TestTheLevelCountsEveryQuestionAndEveryLook(t *testing.T) {
	asked := func(questions int, second, inPairs bool) result.Comparison {
		p := result.Paired{Settled: &result.Settled{Questions: questions, Second: second}}
		if inPairs {
			p.Checks = &result.RunChecks{}
		}
		return result.Comparison{Metrics: result.Ordered[result.Paired]{{Key: "tokens", Value: p}}}
	}
	for name, c := range map[string]struct {
		comparison result.Comparison
		firstPart  bool
		want       float64
	}{
		"one question":                         {asked(1, false, false), false, 0.05},
		"three at once":                        {asked(3, false, false), false, 0.05 / 3},
		"five second questions":                {asked(5, true, false), false, 0.01},
		"three of a recording, seen twice":     {asked(3, false, true), false, 0.025 / 3},
		"three of a first part":                {asked(3, false, true), true, 0.025 / 3},
		"two second questions of a recording":  {asked(2, true, true), false, 0.025},
		"a second question of a first part":    {asked(2, true, true), true, 0},
		"too few items to ask anything":        {result.Comparison{Metrics: result.Ordered[result.Paired]{{Key: "tokens"}}}, false, 0},
		"nothing was measured for this answer": {result.Comparison{}, false, 0},
	} {
		if got := Level(result.Result{FirstPart: c.firstPart, Comparisons: []result.Comparison{c.comparison}}, c.comparison); math.Abs(got-c.want) > 1e-12 {
			t.Errorf("%s: got %v, want %v", name, got, c.want)
		}
	}
}

func TestHowManyExamplesHaveToAgree(t *testing.T) {
	main, others := EachLook, significant/10
	for _, c := range []struct {
		examples     int
		level        float64
		wins, fewest int
	}{
		{6, significant, 6, 6}, {6, main, 0, 7}, {7, main, 7, 7}, {7, main / 2, 0, 8}, {8, main / 2, 8, 8}, {7, main / 3, 0, 8}, {8, main / 3, 8, 8},
		{8, others, 0, 9}, {9, others, 9, 9}, {13, main, 11, 7}, {13, main / 3, 12, 8}, {13, others, 12, 9}, {16, main, 13, 7}, {16, main / 3, 14, 8}, {16, others, 14, 9},
	} {
		if wins, fewest := winsNeeded(c.examples, c.level), FewestFor(c.level); wins != c.wins || fewest != c.fewest {
			t.Errorf("%d examples below %.4f: %d have to agree and %d are the fewest, want %d and %d", c.examples, c.level, wins, fewest, c.wins, c.fewest)
		}
	}
}

func TestTheSmallestVisibleSavingOfRunsUsesTheirScale(t *testing.T) {
	r := rand.New(rand.NewPCG(8, 9))
	runs := amounts(16, func(int, int) float64 { return 100 * math.Exp(0.2*r.NormFloat64()) }, func(int, int) float64 { return 100 * math.Exp(0.2*r.NormFloat64()) }, 4, func(int) string { return "" })
	cheaper, dearer := VisibleInRuns(runs, "lower", 0.01, EachLook), VisibleInRuns(runs, higher, 0.01, EachLook)
	if cheaper == nil || dearer == nil || *cheaper > -5 || *cheaper < -40 || *dearer < 5 || *dearer > 60 {
		t.Fatalf("got %v and %v", cheaper, dearer)
	}
	if got := VisibleInRuns(runs[:6*4], "lower", 0.01, EachLook); got != nil {
		t.Errorf("six jobs cannot prove a saving at 2.5 percent: got %v", *got)
	}
}

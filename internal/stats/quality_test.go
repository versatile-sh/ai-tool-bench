package stats

import (
	"math"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

func counts(values ...int) []CountPair {
	var pairs []CountPair
	for i := 0; i+3 < len(values); i += 4 {
		pairs = append(pairs, CountPair{&result.Count{Passed: values[i], Total: values[i+1]}, &result.Count{Passed: values[i+2], Total: values[i+3]}})
	}
	return pairs
}

func TestProportionsMatchStatsmodels(t *testing.T) {
	var data struct {
		Proportions []struct {
			Reference, Candidate result.Count
			Wilson, Difference   [2]float64
		}
	}
	readData(t, "scipy.json", &data)
	if len(data.Proportions) == 0 {
		t.Fatal("no proportion in the reference")
	}
	for _, c := range data.Proportions {
		got := Outcome([]CountPair{{&c.Reference, &c.Candidate}}, MarginPoints)
		for end := range 2 {
			if !near(Wilson(c.Candidate)[end], c.Wilson[end], 0.0501) || !near(got.Candidate.CI95Pct[end], c.Wilson[end], 0.0501) {
				t.Errorf("%v: Wilson %v want %v", c.Candidate, Wilson(c.Candidate), c.Wilson)
			}
			if !near(got.CI95Points[end], c.Difference[end], 0.0501) {
				t.Errorf("%v against %v: got %v want %v", c.Candidate, c.Reference, *got.CI95Points, c.Difference)
			}
		}
	}
}

func TestOutcomeVerdicts(t *testing.T) {
	for name, c := range map[string]struct {
		pairs  []CountPair
		margin float64
		want   string
	}{
		"a small loss is excluded":               {counts(86, 90, 87, 90), 10, result.QualityHeld},
		"the same data with a stricter margin":   {counts(86, 90, 87, 90), 5, result.QualityNotProven},
		"no failure in too few runs":             {counts(32, 32, 32, 32), 10, result.QualityNotProven},
		"a clear loss":                           {counts(90, 90, 60, 90), 10, result.QualityWorse},
		"a clear gain":                           {counts(40, 90, 75, 90), 10, result.QualityBetter},
		"a small but proven loss is not held":    {counts(1000, 1000, 980, 1000), 10, result.QualityWorse},
		"nothing measured":                       {nil, 10, result.QualityNotProven},
		"runs without a result prove no quality": {counts(0, 0, 0, 0), 10, result.QualityNotProven},
	} {
		if got := Outcome(c.pairs, c.margin); got.Verdict != c.want || got.MarginPoints != c.margin {
			t.Errorf("%s: got %q, margin %v want %q", name, got.Verdict, got.MarginPoints, c.want)
		}
	}
}

func TestOutcomeCountsItemsAndRuns(t *testing.T) {
	pairs := append(counts(5, 5, 4, 5, 2, 5, 5, 5, 1, 2, 2, 4, 5, 5, 0, 5), CountPair{nil, &result.Count{Passed: 1, Total: 1}},
		CountPair{&result.Count{Passed: 1, Total: 1}, nil}, CountPair{&result.Count{Passed: 1, Total: 1}, &result.Count{}})
	got := Outcome(pairs, MarginPoints)
	if got.Better != 1 || got.Worse != 2 || got.Equal != 1 || *got.SignTestP != 1 {
		t.Errorf("items: %+v", got)
	}
	if got.Reference.Count != (result.Count{Passed: 13, Total: 17}) || got.Candidate.Count != (result.Count{Passed: 11, Total: 19}) {
		t.Errorf("runs: %+v against %+v", got.Candidate.Count, got.Reference.Count)
	}
	if got.Reference.Pct != 76.5 || got.Candidate.Pct != 57.9 || got.DifferencePoints != -18.6 {
		t.Errorf("percentages: %+v", got)
	}
}

func TestSwappingTheSidesMirrorsTheOutcome(t *testing.T) {
	a, b := Outcome(counts(40, 90, 75, 88), MarginPoints), Outcome(counts(75, 88, 40, 90), MarginPoints)
	if a.DifferencePoints != -b.DifferencePoints || a.CI95Points[0] != -b.CI95Points[1] || a.CI95Points[1] != -b.CI95Points[0] {
		t.Errorf("got %v, swapped %v", *a.CI95Points, *b.CI95Points)
	}
	if a.Verdict != result.QualityBetter || b.Verdict != result.QualityWorse {
		t.Errorf("got %s, swapped %s", a.Verdict, b.Verdict)
	}
}

func TestQualityIsRarelyCalledHeldWhenItIsLost(t *testing.T) {
	const reference, candidate, runs = 0.95, 0.85, 90
	var held float64
	for a := 0; a <= runs; a++ {
		for b := 0; b <= runs; b++ {
			if Outcome(counts(a, runs, b, runs), MarginPoints).Verdict == result.QualityHeld {
				held += binomial(runs, a, reference) * binomial(runs, b, candidate)
			}
		}
	}
	if held > 0.03 {
		t.Errorf("a loss of exactly 10 points is called held in %.1f%% of samples", 100*held)
	}
	t.Logf("a loss of exactly 10 points is called held in %.1f%% of samples", 100*held)
}

func binomial(n, k int, p float64) float64 {
	all, _ := math.Lgamma(float64(n + 1))
	in, _ := math.Lgamma(float64(k + 1))
	out, _ := math.Lgamma(float64(n - k + 1))
	return math.Exp(all - in - out + float64(k)*math.Log(p) + float64(n-k)*math.Log1p(-p))
}

func TestInformationIsComparedPieceByPiece(t *testing.T) {
	for name, c := range map[string]struct {
		reference, candidate, both, wanted int
		points                             float64
		better, worse, equal               int
		want                               string
	}{
		"everything is there":             {614, 614, 614, 614, 0, 0, 0, 614, result.QualityHeld},
		"most is missing":                 {614, 94, 94, 614, -84.7, 0, 520, 94, result.QualityWorse},
		"one of many is missing":          {30_000, 29_999, 29_999, 30_000, -0.1, 0, 1, 29_999, result.QualityWorse},
		"more than an incomplete side":    {247, 270, 247, 279, 8.2, 23, 0, 256, result.QualityBetter},
		"more in all, and some is lost":   {247, 270, 239, 279, 8.2, 31, 8, 240, result.QualityWorse},
		"as much, but not the same":       {1, 1, 0, 3, 0, 1, 1, 1, result.QualityWorse},
		"both sides lost the same pieces": {5, 5, 5, 9, 0, 0, 0, 9, result.QualityHeld},
		"nothing to look for":             {0, 0, 0, 0, 0, 0, 0, 0, result.QualityNotProven},
	} {
		got := Shown(result.Count{Passed: c.reference, Total: c.wanted}, result.Count{Passed: c.candidate, Total: c.wanted}, c.both)
		if got.Verdict != c.want || got.Better != c.better || got.Worse != c.worse || got.Equal != c.equal || !near(got.DifferencePoints, c.points, 1e-9) {
			t.Errorf("%s: got %+v", name, got)
		}
		if got.Reference.Passed != c.reference || got.CI95Points != nil || got.Candidate.CI95Pct != nil || got.SignTestP != nil {
			t.Errorf("%s: got %+v", name, got)
		}
	}
}

func TestStateNeedsQualityForAGoodSaving(t *testing.T) {
	for _, c := range []struct{ deciding, quality, want string }{
		{improves, result.QualityHeld, result.SavesQualityHeld},
		{improves, result.QualityBetter, result.SavesQualityHeld},
		{improves, result.QualityWorse, result.SavesQualityLost},
		{improves, result.QualityNotProven, result.SavesQualityNotProven},
		{improves, "", result.SavesQualityNotMeasured},
		{notProven, result.QualityHeld, result.SavingNotProven},
		{noChange, result.QualityHeld, result.NoChange},
		{worsens, result.QualityBetter, result.CostsMore},
		{noData, result.QualityHeld, result.NoData},
		{tooFew, result.QualityHeld, result.TooFew},
	} {
		var outcomes result.Ordered[result.Quality]
		if c.quality != "" {
			outcomes.Set("first", result.Quality{Verdict: c.quality})
			outcomes.Set("second", result.Quality{Verdict: result.QualityHeld})
		}
		if got := State(result.Paired{Verdict: c.deciding}, outcomes); got != c.want {
			t.Errorf("%s with quality %q: got %s want %s", c.deciding, c.quality, got, c.want)
		}
	}
}

func TestWrongThingsAreCountedPerFamilyAndNoneIsANumber(t *testing.T) {
	got := Wrong([]WrongPair{
		{Family: "a", Reference: 9, Candidate: 0}, {Family: "a", Reference: 0, Candidate: 2},
		{Family: "b", Reference: 1, Candidate: 4},
		{Reference: 3, Candidate: 1}, {Reference: 3, Candidate: 0}, {Reference: 0, Candidate: 0},
	})
	if want := (result.Wrong{Reference: 16, Candidate: 7, Fewer: 3, More: 1, Equal: 1, SignTestP: 0.625}); got != want {
		t.Errorf("got %+v want %+v", got, want)
	}
}

func TestAPromiseIsNoQualityCheck(t *testing.T) {
	kept := result.Quality{Candidate: result.Pass{Promise: true}, Verdict: result.QualityHeld}
	check := result.Quality{Verdict: result.QualityNotProven}
	only := result.Ordered[result.Quality]{{Key: "promised", Value: kept}}
	if got := State(result.Paired{Verdict: improves}, only); got != result.SavesQualityNotMeasured || FirstCheck(only) != nil {
		t.Errorf("got %s when only a promise was asked", got)
	}
	both := append(only, result.Entry[result.Quality]{Key: "seen", Value: check})
	if got := State(result.Paired{Verdict: improves}, both); got != result.SavesQualityNotProven || FirstCheck(both) != &both[1].Value {
		t.Errorf("got %s with a promise before the check", got)
	}
}

func TestOnlyACompleteCountReadsAsAHundredPercent(t *testing.T) {
	for _, c := range []struct {
		passed int
		want   float64
	}{{29_999, 99.9}, {30_000, 100}} {
		count := result.Count{Passed: c.passed, Total: 30_000}
		shown := Shown(count, count, c.passed)
		for name, got := range map[string]float64{
			"complete": Complete(count).Pct, "sampled": Sampled(count).Pct,
			"reference": shown.Reference.Pct, "candidate": shown.Candidate.Pct,
		} {
			if got != c.want {
				t.Errorf("%s: %d of 30,000 reads as %v%%, want %v%%", name, c.passed, got, c.want)
			}
		}
	}
}

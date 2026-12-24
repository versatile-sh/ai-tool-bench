package stats

import "testing"

var allBetter = []float64{-28, -29, -39, -39, -39, -40}

func changed(changes []float64) []Pair {
	pairs := make([]Pair, len(changes))
	for i, change := range changes {
		before, after := 100.0, 100+change
		pairs[i] = Pair{Reference: &before, Candidate: &after}
	}
	return pairs
}

func TestAnIntervalThatReachesZeroOnlyTakesAProofAway(t *testing.T) {
	saved := changed(allBetter)
	cost := make([]Pair, len(saved))
	for i, p := range saved {
		cost[i] = Pair{Reference: p.Candidate, Candidate: p.Reference}
	}
	for name, pairs := range map[string][]Pair{"every item improved": saved, "every item got worse": cost} {
		got := Compare(pairs, "lower", 0, true)
		if got.CI95Pct[0] >= 0 || got.CI95Pct[1] <= 0 || got.SignTestP >= significant {
			t.Fatalf("%s: the example no longer shows the limit: %+v", name, got.Effect)
		}
		if got.Verdict != notProven || got.Stress.Robust {
			t.Errorf("%s: got %q, robust %v", name, got.Verdict, got.Stress.Robust)
		}
	}
}

func TestDrawsWithoutSpreadKeepTheOriginalSpread(t *testing.T) {
	same := Compare(changed([]float64{-30, -30, -30, -30, -30, -30}), "lower", 0, false)
	if *same.CI95Pct != [2]float64{-30, -30} || same.Verdict != improves {
		t.Errorf("equal changes: %+v, %q", same.CI95Pct, same.Verdict)
	}
}

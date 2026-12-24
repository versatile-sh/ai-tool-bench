package stats

import (
	"slices"
	"testing"
)

func TestEveryDrawIsCountedAsOftenAsItHappens(t *testing.T) {
	for _, logs := range [][]float64{{-0.4, -0.1, 0.2}, {-0.7, -0.3, -0.3, 0.1, 0.4}, {-0.9, -0.5, -0.4, -0.2, 0.1, 0.3, 0.35}} {
		center, spread := meanAndError(logs)
		total := 1
		for range logs {
			total *= len(logs)
		}
		distances, drawn := make([]float64, total), make([]float64, len(logs))
		for i := range distances {
			for j, rest := 0, i; j < len(drawn); j, rest = j+1, rest/len(logs) {
				drawn[j] = logs[rest%len(logs)]
			}
			distances[i] = distance(drawn, center, spread)
		}
		slices.Sort(distances)
		cut := total / 40
		low, high := bootstrapEvery(logs)
		if !near(low, center-distances[total-1-cut]*spread, 1e-9) || !near(high, center-distances[cut]*spread, 1e-9) {
			t.Errorf("%d values: got %v to %v, one by one %v to %v", len(logs), low, high, center-distances[total-1-cut]*spread, center-distances[cut]*spread)
		}
	}
	if low, high := bootstrapT([]float64{0.5}, 1, resamples); low != 0.5 || high != 0.5 {
		t.Errorf("one value: got %v to %v", low, high)
	}
}

func TestTooFewValuesGetNoInterval(t *testing.T) {
	if got := Compare(changed([]float64{-14.28, -14.26, -40, -30, -20}), "lower", 0, true); got.CI95Pct != nil || got.Verdict != tooFew {
		t.Errorf("got %+v, %q", got.CI95Pct, got.Verdict)
	}
}

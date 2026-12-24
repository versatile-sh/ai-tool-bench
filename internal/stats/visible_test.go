package stats

import "testing"

func TestTheSmallestVisibleSavingFollowsTheDirectionAndTheNoise(t *testing.T) {
	logs := []float64{-0.9, -0.5, -0.4, -0.2, 0.1, 0.3, 0.35, 0.6}
	quiet, opposite := make([]float64, len(logs)), make([]float64, len(logs))
	for i, v := range logs {
		quiet[i], opposite[i] = v/10, -v
	}
	lower, less, up := visible(logs, "lower"), visible(quiet, "lower"), visible(opposite, higher)
	if lower >= less || less >= 0 {
		t.Errorf("less noise shows smaller savings: %v and %v", lower, less)
	}
	if back := percent(100 / (100 + lower)); !near(back, up, 0.5) {
		t.Errorf("higher is better: got %v want %v", up, back)
	}
	if got := visible([]float64{-0.5, -0.5, -0.5, -0.5, -0.5, -0.5}, "lower"); got != 0 {
		t.Errorf("without noise: got %v", got)
	}
}

func TestNothingIsVisibleBelowSixItems(t *testing.T) {
	pairs := changed([]float64{-28, -29, -39, -39, -40})
	if got := Visible(pairs, "lower"); got != nil {
		t.Errorf("five items: got %v", *got)
	}
	if got := Visible(changed(allBetter), "lower"); got == nil || *got >= 0 {
		t.Errorf("six items: got %v", got)
	}
}

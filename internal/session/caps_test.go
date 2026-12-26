package session

import (
	"strings"
	"testing"
)

func TestASizeThatCannotKeepOneRoundFreeIsRefused(t *testing.T) {
	task := Task{ID: "one", Group: "g"}
	plan := func(limit float64) *Plan {
		return &Plan{Arms: make([]Arm, 4), Queue: []Task{task}, MaxSessionUSD: 1.5, Sizes: map[string]Size{"pilot": {Runs: 1, MaxTotalUSD: limit}}}
	}
	if err := plan(6).validateCaps(); err != nil {
		t.Error(err)
	}
	err := plan(5).validateCaps()
	if err == nil || !strings.Contains(err.Error(), "max_total_usd is 5.00, and one round needs 6.00") {
		t.Errorf("%v", err)
	}
	two := plan(5)
	two.Models, two.Prices = []string{"a", "b"}, map[string]Price{"a": {Output: 1}, "b": {Output: 2}}
	two.Parts = []Part{{Name: "half", Groups: []string{"g"}, Arms: []string{"x", "y"}}}
	if err := two.validateCaps(); err != nil {
		t.Error(err)
	}
	two.Parts[0].MaxTotalUSD = map[string]float64{"pilot": 2}
	if err := two.validateCaps(); err == nil || !strings.Contains(err.Error(), "of the part half") {
		t.Errorf("%v", err)
	}
}

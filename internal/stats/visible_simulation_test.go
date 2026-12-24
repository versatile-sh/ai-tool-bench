//go:build simulation

package stats

import (
	"fmt"
	"math/rand/v2"
	"testing"
)

func TestTheSmallestVisibleSavingIsFoundInFourOfFiveRepeats(t *testing.T) {
	t.Parallel()
	const tests, trials = 12, 100
	for _, c := range []struct{ items, questions int }{{6, 1}, {8, 1}, {12, 1}, {20, 1}, {40, 1}, {8, 3}, {12, 3}, {20, 3}, {40, 3}} {
		t.Run(fmt.Sprintf("%d items, %d questions", c.items, c.questions), func(t *testing.T) {
			t.Parallel()
			rng, logs, found := rand.New(rand.NewPCG(uint64(c.items), 21)), make([]float64, c.items), 0
			level := significant / float64(c.questions)
			for range tests {
				for i := range logs {
					logs[i] = 0.3 * rng.NormFloat64()
				}
				shift, _ := visible(logs, "lower", stillLogs(0), level)
				for range trials {
					for i := range logs {
						logs[i] = 0.3*rng.NormFloat64() + shift
					}
					if d := decide(logs, stillLogs(0), "lower", seed, stressResamples); d.verdict == improves && d.p < level {
						found++
					}
				}
			}
			share := 100 * float64(found) / tests / trials
			t.Logf("found in %.0f of 100 repeats", share)
			least := 70.0
			if c.items < 10 {
				least = 55
			}
			if share < least || share > 92 {
				t.Errorf("found in %.0f of 100 repeats, not about 80", share)
			}
		})
	}
}

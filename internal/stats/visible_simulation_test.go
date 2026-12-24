//go:build simulation

package stats

import (
	"fmt"
	"math"
	"math/rand/v2"
	"testing"
)

func TestTheSmallestVisibleSavingIsFoundInFourOfFiveRepeats(t *testing.T) {
	t.Parallel()
	const tests, trials = 12, 100
	for _, items := range []int{6, 8, 12, 20, 40} {
		t.Run(fmt.Sprint(items), func(t *testing.T) {
			t.Parallel()
			rng, logs, found := rand.New(rand.NewPCG(uint64(items), 21)), make([]float64, items), 0
			for range tests {
				for i := range logs {
					logs[i] = 0.3 * rng.NormFloat64()
				}
				shift := math.Log(1 + visible(logs, "lower")/100)
				for range trials {
					for i := range logs {
						logs[i] = 0.3*rng.NormFloat64() + shift
					}
					if decide(logs, "lower", seed, stressResamples).verdict == improves {
						found++
					}
				}
			}
			share := 100 * float64(found) / tests / trials
			t.Logf("found in %.0f of 100 repeats", share)
			least := 70.0
			if items < 10 {
				least = 55
			}
			if share < least || share > 92 {
				t.Errorf("found in %.0f of 100 repeats, not about 80", share)
			}
		})
	}
}

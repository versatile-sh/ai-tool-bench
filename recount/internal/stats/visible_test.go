package stats

import (
	"math"
	"math/rand/v2"
	"testing"
)

func TestFewestBetter(t *testing.T) {
	for n, want := range map[int]int{6: 6, 8: 8, 9: 8, 10: 9, 12: 10, 20: 15} {
		if got := fewestBetter(n); got != want {
			t.Errorf("%d items: got %d, want %d", n, got, want)
		}
	}
}

func TestSmallestVisibleIsFoundInFourOfFive(t *testing.T) {
	random := rand.New(rand.NewPCG(1, 2))
	const size, trials = 30, 400
	values := make([]float64, size)
	for i := range values {
		values[i] = 0.3 * random.NormFloat64()
	}
	spread := 0.0
	for _, value := range values {
		spread += math.Pow(value-mean(values), 2) / (size - 1)
	}
	real := SmallestVisible(values, false, 500)
	found := 0
	for range trials {
		fresh := make([]float64, size)
		for i := range fresh {
			fresh[i] = math.Sqrt(spread)*random.NormFloat64() - real
		}
		counts := count(fresh)
		if highEnd(random, fresh) < 0 && SignTest(counts.Lower, counts.Higher) < enough && counts.Lower > counts.Higher {
			found++
		}
	}
	if share := float64(found) / trials; share < 0.72 || share > 0.88 {
		t.Errorf("a change of %.3f was found in %.2f of the trials, want about 0.8", real, share)
	}
}

func TestSmallestVisibleScalesAndTurns(t *testing.T) {
	values := []float64{-1, -0.4, 0.1, 0.2, 0.3, 0.35, 0.4, 0.5}
	turned, moved := make([]float64, len(values)), make([]float64, len(values))
	for i, value := range values {
		turned[i], moved[i] = -value, 2*value+7
	}
	near(t, "turned", SmallestVisible(turned, true, 500), SmallestVisible(values, false, 500))
	if got, want := SmallestVisible(moved, false, 500), 2*SmallestVisible(values, false, 500); math.Abs(got-want) > 1e-9*want {
		t.Errorf("twice the spread: got %v, want %v", got, want)
	}
	if got := SmallestVisible(make([]float64, 6), false, 500); got != 0 {
		t.Errorf("no spread: got %v", got)
	}
}

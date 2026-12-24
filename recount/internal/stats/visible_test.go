package stats

import (
	"math"
	"math/rand/v2"
	"testing"
)

const five = 0.05

func TestFewestBetter(t *testing.T) {
	for _, c := range []struct {
		n     int
		level float64
		want  int
	}{{6, five, 6}, {8, five, 8}, {9, five, 8}, {10, five, 9}, {12, five, 10}, {20, five, 15}, {6, five / 2, 0}, {7, five / 2, 7}, {7, five / 6, 0}, {8, five / 6, 8}, {13, five / 6, 12}, {16, five / 2, 13}, {16, five / 6, 14}, {8, five / 10, 0}, {9, 0, 0}} {
		if got := FewestBetter(c.n, c.level); got != c.want {
			t.Errorf("%d items below %.4f: got %d, want %d", c.n, c.level, got, c.want)
		}
	}
}

func smallest(t *testing.T, values []float64, higherIsBetter bool, level float64) float64 {
	t.Helper()
	distance, possible := SmallestVisible(values, higherIsBetter, level, 0, 500)
	if !possible {
		t.Fatalf("%d values prove nothing below %.4f", len(values), level)
	}
	return distance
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
	const three = five / 3
	real := smallest(t, values, false, three)
	found := 0
	for range trials {
		fresh := make([]float64, size)
		for i := range fresh {
			fresh[i] = math.Sqrt(spread)*random.NormFloat64() - real
		}
		counts := count(fresh)
		if highEnd(random, fresh) < 0 && SignTest(counts.Lower, counts.Higher) < three && counts.Lower > counts.Higher {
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
	one := smallest(t, values, false, five)
	near(t, "turned", smallest(t, turned, true, five), one)
	if got, want := smallest(t, moved, false, five), 2*one; math.Abs(got-want) > 1e-9*want {
		t.Errorf("twice the spread: got %v, want %v", got, want)
	}
	if got := smallest(t, make([]float64, 6), false, five); got != 0 {
		t.Errorf("no spread: got %v", got)
	}
	if got, possible := SmallestVisible(values, false, five/10, 0, 500); possible {
		t.Errorf("eight values cannot answer ten questions: got %v", got)
	}
	if got, _ := SmallestVisible(make([]float64, 6), false, five, 0.01, 500); got != 0.01 {
		t.Errorf("a vote needs more than the margin: got %v", got)
	}
}

package stats

import (
	"math"
	"math/rand/v2"
	"slices"
)

const (
	repeats      = 500
	repeatDraws  = 1_000
	repeatsFound = 0.8
)

// Visible is the smallest real improvement in percent that a test like this one proves in 80 of 100 repeats, although
// its coin test has to stay below that level. It is nil when so few examples cannot prove any improvement.
func Visible(pairs []Pair, better string, smallest, level float64) *float64 {
	logs := independent(usableSamples(pairs))
	shift, possible := visible(logs, better, stillLogs(smallest), level)
	if !possible {
		return nil
	}
	return new(percent(math.Exp(shift)))
}

// VisibleInRuns is the same for an amount over runs that were made in pairs.
func VisibleInRuns(runs []Used, better string, smallest, level float64) *float64 {
	values, _, _, _ := byFamily(runs)
	shift, possible := visible(values, better, stillBalances(smallest), level)
	if !possible || math.Abs(shift) >= 1 {
		return nil
	}
	return new(changeOf(shift))
}

func visible(values []float64, better string, unmoved still, level float64) (shift float64, possible bool) {
	n, center := len(values), mean(values)
	wins := winsNeeded(n, level)
	if n < FewestItems || wins == 0 {
		return 0, false
	}
	_, spread := meanAndError(values)
	wider := math.Sqrt(float64(n) / float64(n-1))
	centred, margin := make([]float64, n), -unmoved.low
	if better == higher {
		margin = unmoved.high
	}
	for i, v := range values {
		centred[i] = (v - center) * wider
		if better == higher {
			centred[i] = -centred[i]
		}
	}
	slices.Sort(centred)
	again := shiftNeeded(n, wins, margin, func(rng *rand.Rand) float64 { return centred[rng.IntN(n)] })
	bell := shiftNeeded(n, wins, margin, func(rng *rand.Rand) float64 { return spread * math.Sqrt(float64(n)) * rng.NormFloat64() })
	shift = max(0, again, bell)
	if better == higher {
		return shift, true
	}
	return -shift, true
}

func shiftNeeded(n, wins int, margin float64, draw func(*rand.Rand) float64) float64 {
	rng, values, needed := repeatable(seed), make([]float64, n), make([]float64, repeats)
	for i := range needed {
		for j := range values {
			values[j] = draw(rng)
		}
		slices.Sort(values)
		_, high := bootstrapDrawn(values, seed, repeatDraws)
		needed[i] = max(high, values[wins-1]+margin)
	}
	return Percentile(needed, repeatsFound)
}

func winsNeeded(n int, level float64) int {
	for wins := n/2 + 1; wins <= n; wins++ {
		if SignTest(wins, n-wins) < level {
			return wins
		}
	}
	return 0
}

// FewestFor is the smallest number of independent examples that can prove anything at that level, all of them better.
func FewestFor(level float64) int {
	n := FewestItems
	for level > 0 && winsNeeded(n, level) == 0 {
		n++
	}
	return n
}

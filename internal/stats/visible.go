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

// Visible is the smallest real improvement in percent that a test like this one proves in 80 of 100 repeats.
// It is nil below FewestItems, where nothing can be proven.
func Visible(pairs []Pair, better string) *float64 {
	logs := independent(usableSamples(pairs))
	if len(logs) < FewestItems {
		return nil
	}
	seen := visible(logs, better)
	return &seen
}

func visible(logs []float64, better string) float64 {
	n, center := len(logs), mean(logs)
	_, spread := meanAndError(logs)
	wider := math.Sqrt(float64(n) / float64(n-1))
	centred := make([]float64, n)
	for i, v := range logs {
		centred[i] = (v - center) * wider
		if better == higher {
			centred[i] = -centred[i]
		}
	}
	slices.Sort(centred)
	again := shiftNeeded(n, func(rng *rand.Rand) float64 { return centred[rng.IntN(n)] })
	bell := shiftNeeded(n, func(rng *rand.Rand) float64 { return spread * math.Sqrt(float64(n)) * rng.NormFloat64() })
	shift := max(0, again, bell)
	if better == higher {
		return percent(math.Exp(shift))
	}
	return percent(math.Exp(-shift))
}

func shiftNeeded(n int, draw func(*rand.Rand) float64) float64 {
	rng, values, needed := repeatable(seed), make([]float64, n), make([]float64, repeats)
	last := winsNeeded(n) - 1
	for i := range needed {
		for j := range values {
			values[j] = draw(rng)
		}
		slices.Sort(values)
		_, high := bootstrapDrawn(values, seed, repeatDraws)
		needed[i] = max(high, values[last])
	}
	return Percentile(needed, repeatsFound)
}

func winsNeeded(n int) int {
	for wins := n/2 + 1; wins < n; wins++ {
		if SignTest(wins, n-wins) < significant {
			return wins
		}
	}
	return n
}

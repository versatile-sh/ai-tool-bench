package stats

import (
	"math"
	"math/rand/v2"
	"slices"
)

const (
	zero      = 1e-12
	countable = 40
)

// RandomSigns is the probability that random signs give a mean at least as far from zero.
type RandomSigns struct {
	P     float64
	Exact bool
}

// FlipSigns counts every choice of signs for up to 40 changed items and draws at random above that.
func FlipSigns(logs []float64) RandomSigns {
	var changed []float64
	observed := 0.0
	for _, log := range logs {
		observed += log
		if math.Abs(log) > zero {
			changed = append(changed, math.Abs(log))
		}
	}
	threshold := math.Abs(observed) - 1e-9
	if len(changed) == 0 || threshold <= 0 {
		return RandomSigns{P: 1, Exact: true}
	}
	if len(changed) > countable {
		return RandomSigns{P: drawSigns(changed, threshold)}
	}
	half := len(changed) / 2
	left, right := signedSums(changed[:half]), signedSums(changed[half:])
	reached, from := 0, len(right)
	for _, sum := range left {
		for from > 0 && sum+right[from-1] >= threshold {
			from--
		}
		reached += len(right) - from
	}
	return RandomSigns{P: math.Ldexp(float64(reached), 1-len(changed)), Exact: true}
}

func signedSums(values []float64) []float64 {
	sums := []float64{0}
	for _, value := range values {
		next := make([]float64, 0, 2*len(sums))
		for _, sum := range sums {
			next = append(next, sum-value, sum+value)
		}
		sums = next
	}
	slices.Sort(sums)
	return sums
}

func drawSigns(values []float64, threshold float64) float64 {
	random := rand.New(rand.NewPCG(12, 23))
	reached := 0
	for range ownDraws {
		sum := 0.0
		for _, value := range values {
			if random.IntN(2) == 0 {
				value = -value
			}
			sum += value
		}
		if math.Abs(sum) >= threshold {
			reached++
		}
	}
	return max(1, float64(reached)) / ownDraws
}

// Accepts says whether a run of 10,000 draws may publish the value: five standard errors and rounding.
func (r RandomSigns) Accepts(published float64) bool {
	const rounding = 0.00005
	draws := float64(publishedDraws)
	if !r.Exact {
		draws = 1 / (1.0/publishedDraws + 1.0/ownDraws)
	}
	low, high := max(0, published-rounding-1.0/publishedDraws), min(1, published+rounding)
	if r.P >= low && r.P <= high {
		return true
	}
	nearest := low
	if r.P > high {
		nearest = high
	}
	return draws*divergence(nearest, r.P) <= deviations*deviations/2
}

func divergence(seen, expected float64) float64 {
	part := func(a, b float64) float64 {
		if a == 0 {
			return 0
		}
		return a * math.Log(a/b)
	}
	return part(seen, expected) + part(1-seen, 1-expected)
}

package stats

import (
	"cmp"
	"math"
	"math/rand/v2"
	"slices"
)

const (
	drawsOfOne   = 1_000
	foundInShare = 0.8
	enough       = 0.05
)

// SmallestVisible returns the change, as a logarithm, that a test like this one proves in four of five repeats.
func SmallestVisible(values []float64, higherIsBetter bool, experiments int) float64 {
	n := len(values)
	center, stretch := mean(values), math.Sqrt(float64(n)/float64(n-1))
	if higherIsBetter {
		stretch = -stretch
	}
	spread := 0.0
	measured := make([]float64, n)
	for i, value := range values {
		measured[i] = stretch * (value - center)
		spread += measured[i] * measured[i] / float64(n)
	}
	spread = math.Sqrt(spread)
	random := rand.New(rand.NewPCG(80, 5))
	again := func() float64 { return measured[random.IntN(n)] }
	bell := func() float64 { return spread * random.NormFloat64() }
	return max(0, distance(random, n, experiments, again), distance(random, n, experiments, bell))
}

func distance(random *rand.Rand, n, experiments int, next func() float64) float64 {
	distances := make([]float64, experiments)
	values := make([]float64, n)
	place := fewestBetter(n) - 1
	for i := range distances {
		for j := range values {
			values[j] = next()
		}
		high := highEnd(random, values)
		slices.Sort(values)
		distances[i] = max(high, values[place])
	}
	return Percentile(distances, foundInShare)
}

func fewestBetter(n int) int {
	for better := n / 2; better < n; better++ {
		if 2*better > n && SignTest(better, n-better) < enough {
			return better
		}
	}
	return n
}

func highEnd(random *rand.Rand, values []float64) float64 {
	n := len(values)
	center := mean(values)
	centered, squares := make([]float64, n), 0.0
	for i, value := range values {
		centered[i] = value - center
		squares += centered[i] * centered[i]
	}
	spread := spreadOf(0, squares, n)
	if spread == 0 {
		return center
	}
	errors := make([]float64, drawsOfOne)
	for i := range errors {
		total, squares := 0.0, 0.0
		for range n {
			value := centered[random.IntN(n)]
			total += value
			squares += value * value
		}
		errors[i] = total / float64(n) / cmp.Or(spreadOf(total, squares, n), spread)
	}
	slices.Sort(errors)
	return center - errors[int(tail*drawsOfOne)]*spread
}

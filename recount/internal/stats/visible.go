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
)

// SmallestVisible returns how far the values have to move until a test like this one proves it in four of five repeats.
// The coin has to stay below the level, and a vote needs a move beyond the margin. It is false when nothing is enough.
func SmallestVisible(values []float64, higherIsBetter bool, level, margin float64, experiments int) (float64, bool) {
	n := len(values)
	needed := FewestBetter(n, level)
	if needed == 0 {
		return 0, false
	}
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
	return max(0, distance(random, n, needed, margin, experiments, again), distance(random, n, needed, margin, experiments, bell)), true
}

func distance(random *rand.Rand, n, needed int, margin float64, experiments int, next func() float64) float64 {
	distances := make([]float64, experiments)
	values := make([]float64, n)
	for i := range distances {
		for j := range values {
			values[j] = next()
		}
		high := highEnd(random, values)
		slices.Sort(values)
		distances[i] = max(high, values[needed-1]+margin)
	}
	return Percentile(distances, foundInShare)
}

// FewestBetter returns how many of so many values have to agree until a coin does that too rarely; 0 is never.
func FewestBetter(n int, level float64) int {
	fewest := 0
	for better := n; 2*better > n && SignTest(better, n-better) < level; better-- {
		fewest = better
	}
	return fewest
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

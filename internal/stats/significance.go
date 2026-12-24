package stats

import (
	"cmp"
	"iter"
	"math"
	"math/big"
	"math/rand/v2"
	"slices"

	bench "github.com/versatile-sh/bench-engine/core/stats"
)

const (
	seed            = 20261223
	resamples       = 10_000
	stressResamples = 2_000
	stressSeeds     = 5
	exactItems      = 20
	everyDraw       = 10
)

// SignTest is how often a fair coin splits wins and losses at least this unevenly, in either direction.
func SignTest(wins, losses int) float64 {
	n := int64(wins + losses)
	tail := new(big.Int)
	for k := range int64(min(wins, losses)) + 1 {
		tail.Add(tail, new(big.Int).Binomial(n, k))
	}
	one := big.NewInt(1)
	p, _ := new(big.Rat).SetFrac(tail, new(big.Int).Lsh(one, uint(wins+losses))).Float64()
	return min(1, 2*p)
}

// Holm corrects a family of p-values for the number of questions asked and keeps their order.
func Holm(ps []float64) []float64 {
	return bench.Holm(ps)
}

// Survives says whether a chance is still small enough after the correction for all questions.
func Survives(corrected float64) bool { return below(corrected, significant) }

func repeatable(seed uint64) *rand.Rand {
	return rand.New(rand.NewPCG(seed, 0)) //nolint:gosec // The numbers must repeat on every run; they protect nothing.
}

func interval(logs []float64, seed uint64, resamples int) (low, high float64) {
	low, high = bootstrapT(logs, seed, resamples)
	return math.Exp(low), math.Exp(high)
}

func bootstrapT(logs []float64, seed uint64, resamples int) (low, high float64) {
	if len(logs) <= everyDraw {
		return bootstrapEvery(logs)
	}
	return bootstrapDrawn(logs, seed, resamples)
}

func bootstrapDrawn(logs []float64, seed uint64, resamples int) (low, high float64) {
	rng := repeatable(seed)
	center, spread := meanAndError(logs)
	drawn, distances := make([]float64, len(logs)), make([]float64, resamples)
	for i := range distances {
		for j := range drawn {
			drawn[j] = logs[rng.IntN(len(logs))]
		}
		distances[i] = distance(drawn, center, spread)
	}
	slices.Sort(distances)
	cut := resamples / 40
	return center - float64(distances[resamples-1-cut]*spread), center - float64(distances[cut]*spread)
}

func distance(drawn []float64, center, spread float64) float64 {
	mean, own := meanAndError(drawn)
	if own <= 1e-9*spread {
		own = spread
	}
	if own == 0 {
		return 0
	}
	return (mean - center) / own
}

type outcome struct {
	distance float64
	ways     int
}

func bootstrapEvery(logs []float64) (low, high float64) {
	center, spread := meanAndError(logs)
	var all []outcome
	total := 0
	drawn := make([]float64, 0, len(logs))
	var choose func(from, ways int)
	choose = func(from, ways int) {
		left := len(logs) - len(drawn)
		if left == 0 {
			all = append(all, outcome{distance(drawn, center, spread), ways})
			total += ways
			return
		}
		if from == len(logs) {
			return
		}
		held := len(drawn)
		for times := range left + 1 {
			choose(from+1, ways)
			if times < left {
				ways = ways * (left - times) / (times + 1)
				drawn = append(drawn, logs[from])
			}
		}
		drawn = drawn[:held]
	}
	choose(0, 1)
	slices.SortFunc(all, func(a, b outcome) int { return cmp.Compare(a.distance, b.distance) })
	return center - float64(beyond(slices.Backward(all), total)*spread), center - float64(beyond(slices.All(all), total)*spread)
}

func beyond(outcomes iter.Seq2[int, outcome], total int) float64 {
	seen := 0
	for _, o := range outcomes {
		if seen += o.ways; 40*seen > total {
			return o.distance
		}
	}
	return 0
}

func meanAndError(values []float64) (center, spread float64) {
	center = mean(values)
	if len(values) < 2 {
		return center, 0
	}
	for _, v := range values {
		spread += float64((v - center) * (v - center))
	}
	return center, math.Sqrt(spread / float64(len(values)-1) / float64(len(values)))
}

func flipTest(logs []float64) (p float64, exact bool) {
	var sum, size float64
	for _, v := range logs {
		sum += v
		size += math.Abs(v)
	}
	seen := math.Abs(sum) - 1e-12*max(1, size)
	if len(logs) <= exactItems {
		return flipEvery(logs, seen), true
	}
	return flipSome(logs, seen), false
}

func flipEvery(logs []float64, seen float64) float64 {
	left, right := signedSums(logs[:len(logs)/2]), signedSums(logs[len(logs)/2:])
	hits := 0
	for _, a := range left {
		for _, b := range right {
			if math.Abs(a+b) >= seen {
				hits++
			}
		}
	}
	return float64(hits) / float64(len(left)*len(right))
}

func signedSums(logs []float64) []float64 {
	sums := []float64{0}
	for _, v := range logs {
		next := make([]float64, 0, 2*len(sums))
		for _, s := range sums {
			next = append(next, s+v, s-v)
		}
		sums = next
	}
	return sums
}

func flipSome(logs []float64, seen float64) float64 {
	rng := repeatable(seed)
	hits := 0
	for range resamples {
		var sum float64
		for _, v := range logs {
			if rng.Uint64()&1 == 0 {
				sum += v
			} else {
				sum -= v
			}
		}
		if math.Abs(sum) >= seen {
			hits++
		}
	}
	return float64(hits+1) / float64(resamples+1)
}

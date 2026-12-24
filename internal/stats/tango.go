package stats

import "math"

const twoSided95 = 1.959963984540054

func tango(pairs, wins, losses int) (low, high float64) {
	n, b, c := float64(pairs), float64(wins), float64(losses)
	score := func(d float64) float64 {
		linear := (2*n-b+c)*d - b - c
		onlyReference := (math.Sqrt(linear*linear+8*n*c*d*(1-d)) - linear) / (4 * n)
		gap, spread := b-c-n*d, n*(2*onlyReference+d*(1-d))
		if spread <= 0 {
			return math.Copysign(math.Inf(1), gap)
		}
		return gap / math.Sqrt(spread)
	}
	seen := (b - c) / n
	return 100 * crossing(score, -1, seen, twoSided95), 100 * crossing(score, seen, 1, -twoSided95)
}

func crossing(falling func(float64) float64, low, high, level float64) float64 {
	for range 60 {
		middle := (low + high) / 2
		if falling(middle) > level {
			low = middle
		} else {
			high = middle
		}
	}
	return (low + high) / 2
}

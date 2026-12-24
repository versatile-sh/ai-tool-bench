package stats

import (
	"math"
	"slices"
)

const normal975 = 1.959963984540054

// Holm raises each probability so that the chance of any false word in the whole group stays at the limit.
func Holm(probabilities []float64) []float64 {
	order := ascending(probabilities)
	adjusted := make([]float64, len(probabilities))
	highest := 0.0
	for rank, index := range order {
		highest = max(highest, min(1, float64(len(order)-rank)*probabilities[index]))
		adjusted[index] = highest
	}
	return adjusted
}

func ascending(values []float64) []int {
	order := make([]int, len(values))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int {
		if values[a] < values[b] {
			return -1
		}
		if values[a] > values[b] {
			return 1
		}
		return 0
	})
	return order
}

// Share is a count of successes with its Wilson 95% interval, as shares of one.
type Share struct {
	Rate, Low, High float64
}

// Wilson returns the share and its interval.
func Wilson(passed, total float64) Share {
	rate := passed / total
	square := normal975 * normal975
	center := (rate + square/(2*total)) / (1 + square/total)
	half := normal975 / (1 + square/total) * math.Sqrt(rate*(1-rate)/total+square/(4*total*total))
	return Share{rate, max(0, center-half), min(1, center+half)}
}

// Newcombe returns the interval of the difference between two independent shares.
func Newcombe(reference, candidate Share) (float64, float64) {
	difference := candidate.Rate - reference.Rate
	low := math.Hypot(candidate.Rate-candidate.Low, reference.High-reference.Rate)
	high := math.Hypot(candidate.High-candidate.Rate, reference.Rate-reference.Low)
	return difference - low, difference + high
}

// Package stats recomputes every statistic of the benchmark from pairs of measurements.
package stats

import (
	"math"
	"slices"
	"strconv"
)

const (
	sameShare   = 1e-7
	shownAsZero = 0.05
)

// Pair holds one item measured with both arms; pairs of one named family are not independent.
type Pair struct {
	Reference, Candidate float64
	Family               string
}

// Usable says whether the ratio of the pair and its logarithm exist.
func (p Pair) Usable() bool {
	return p.Reference > 0 && p.Candidate > 0
}

// Counts says how many values fell, rose and stayed.
type Counts struct {
	Lower, Higher, Equal int
}

// Summary holds the exact numbers of one comparison, before any rounding.
type Summary struct {
	N int
	Counts
	ReferenceTotal, CandidateTotal float64
	Total, Median, Typical         float64
	SignTest                       float64
	Values, Votes                  []float64
	// Edge has the two places between which a change is shown as 0.0%.
	Edge [2]float64
}

// Summarise compares usable pairs; only N and the totals count items, everything else counts families.
// A family that changes by less than the smallest share counts as unchanged.
func Summarise(pairs []Pair, smallest float64) Summary {
	summary := Summary{N: len(pairs)}
	var logs []float64
	for _, pair := range pairs {
		summary.ReferenceTotal += pair.Reference
		summary.CandidateTotal += pair.Candidate
		logs = append(logs, math.Log(pair.Candidate/pair.Reference))
	}
	var changes []float64
	for _, family := range Families(pairs) {
		total := 0.0
		for _, member := range family {
			total += logs[member]
		}
		value := total / float64(len(family))
		summary.Values = append(summary.Values, value)
		changes = append(changes, Percent(value))
	}
	summary.Edge = [2]float64{math.Log1p(-shownAsZero / 100), math.Log1p(shownAsZero / 100)}
	summary.Total = 100 * (summary.CandidateTotal/summary.ReferenceTotal - 1)
	summary.Median = Median(changes)
	summary.Typical = Percent(mean(summary.Values))
	return summary.Vote(summary.Values, Moved(summary.Values, smallest, Percent))
}

// Moved replaces every value whose change in percent is smaller than the smallest share by zero.
func Moved(values []float64, smallest float64, percent func(float64) float64) []float64 {
	var out []float64
	for _, value := range values {
		if math.Abs(percent(value)) < 100*smallest-sameShare {
			value = 0
		}
		out = append(out, value)
	}
	return out
}

// Vote gives a summary its values, and the counts and the coin test of what each of them votes.
func (s Summary) Vote(values, votes []float64) Summary {
	s.Values, s.Votes = values, votes
	s.Counts = count(votes)
	s.SignTest = SignTest(s.Lower, s.Higher)
	return s
}

// Families groups the positions of the pairs; a pair without a family stands alone.
func Families(pairs []Pair) [][]int {
	var families [][]int
	known := map[string]int{}
	for i, pair := range pairs {
		if index, ok := known[pair.Family]; ok && pair.Family != "" {
			families[index] = append(families[index], i)
			continue
		}
		known[pair.Family] = len(families)
		families = append(families, []int{i})
	}
	return families
}

func count(logs []float64) Counts {
	var counts Counts
	for _, log := range logs {
		switch {
		case log < -zero:
			counts.Lower++
		case log > zero:
			counts.Higher++
		default:
			counts.Equal++
		}
	}
	return counts
}

// Percent turns a mean logarithm of ratios into a percentage of change.
func Percent(log float64) float64 {
	return 100 * math.Expm1(log)
}

// Percentile reads the value at a share of the way through the ordered values.
func Percentile(values []float64, share float64) float64 {
	ordered := slices.Sorted(slices.Values(values))
	place := share * float64(len(ordered)-1)
	below := int(place)
	if below+1 >= len(ordered) {
		return ordered[len(ordered)-1]
	}
	return ordered[below] + (place-float64(below))*(ordered[below+1]-ordered[below])
}

// Median returns the middle value, or the mean of the two middle ones.
func Median(values []float64) float64 {
	if len(values) == 0 {
		return math.NaN()
	}
	sorted := slices.Sorted(slices.Values(values))
	half := len(sorted) / 2
	if len(sorted)%2 == 1 {
		return sorted[half]
	}
	return (sorted[half-1] + sorted[half]) / 2
}

// SignTest returns the exact two-sided probability of so uneven a split by a fair coin.
func SignTest(first, second int) float64 {
	n := first + second
	tail, ways := 0.0, 1.0
	for k := 0; k <= min(first, second); k++ {
		tail += math.Ldexp(ways, -n)
		ways *= float64(n-k) / float64(k+1)
	}
	return min(1, 2*tail)
}

// Below compares a probability with a limit in the way of the pages, which show four decimals.
func Below(probability, limit float64) bool { return Round(probability, 4) < limit }

// Round keeps the given decimals; an exact tie goes to the even digit.
func Round(value float64, decimals int) float64 {
	rounded, err := strconv.ParseFloat(strconv.FormatFloat(value, 'f', decimals, 64), 64)
	if err != nil {
		return value
	}
	return rounded
}

func mean(values []float64) float64 {
	total := 0.0
	for _, value := range values {
		total += value
	}
	return total / float64(len(values))
}

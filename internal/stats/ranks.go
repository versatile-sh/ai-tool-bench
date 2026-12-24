package stats

import (
	"errors"
	"fmt"
	"math"
	"slices"
)

const countedGroups = 60

// SignedRank is the exact two-sided test of Wilcoxon over paired changes, for the ties and zeros that are really there.
// A change of zero says nothing about a direction and is left out; equal sizes share their rank.
func SignedRank(changes []float64) float64 {
	var sizes []float64
	var up []bool
	for _, v := range changes {
		if v != 0 {
			sizes, up = append(sizes, math.Abs(v)), append(up, v > 0)
		}
	}
	doubled, whole, seen := doubledRanks(sizes), 0, 0
	for i, r := range doubled {
		whole += r
		if up[i] {
			seen += r
		}
	}
	chance := make([]float64, whole+1)
	chance[0] = 1
	reached := 0
	for _, r := range doubled {
		reached += r
		for at := reached; at >= 0; at-- {
			chance[at] /= 2
			if at >= r {
				chance[at] += chance[at-r] / 2
			}
		}
	}
	return bothTails(chance, min(seen, whole-seen))
}

func bothTails(chance []float64, seen int) float64 {
	tail := 0.0
	for _, p := range chance[:seen+1] {
		tail += p
	}
	return min(1, 2*tail)
}

func doubledRanks(values []float64) []int {
	order := make([]int, len(values))
	for i := range order {
		order[i] = i
	}
	slices.SortFunc(order, func(a, b int) int {
		switch {
		case values[a] < values[b]:
			return -1
		case values[a] > values[b]:
			return 1
		default:
			return 0
		}
	})
	ranks := make([]int, len(values))
	for from := 0; from < len(order); {
		to := from + 1
		for to < len(order) && alike(values[order[from]], values[order[to]]) {
			to++
		}
		for _, i := range order[from:to] {
			ranks[i] = from + to + 1
		}
		from = to
	}
	return ranks
}

func alike(a, b float64) bool { return math.Abs(a-b) <= 1e-12*max(math.Abs(a), math.Abs(b)) }

// ErrPaired refuses a test for separate groups when both sides did the same things.
var ErrPaired = errors.New("both sides did the same jobs, so every value has a partner, and this test would forget the partner and take the difference between easy and hard jobs for noise")

// Group is one side of data without partners; Of names what each value was measured on.
type Group struct {
	Of     []string
	Values []float64
}

// Apart is the answer of Mann-Whitney: P, and how often a value of the second group is above one of the first.
// A share of 0.5 means that neither is larger; equal values count half. Exact is false above 60 values in all.
type Apart struct {
	P, ShareAbove float64
	Exact         bool
}

// MannWhitney compares two groups that have nothing in common, and refuses groups that share what was measured.
func MannWhitney(first, second Group) (Apart, error) {
	for _, g := range []Group{first, second} {
		if len(g.Of) != len(g.Values) || len(g.Values) == 0 {
			return Apart{}, fmt.Errorf("a group needs values and a name for each of them, got %d and %d", len(g.Values), len(g.Of))
		}
	}
	for _, name := range second.Of {
		if slices.Contains(first.Of, name) {
			return Apart{}, fmt.Errorf("%q is on both sides: %w", name, ErrPaired)
		}
	}
	n, m := len(first.Values), len(second.Values)
	doubled := doubledRanks(slices.Concat(first.Values, second.Values))
	seen := 0
	for _, r := range doubled[n:] {
		seen += r
	}
	above := float64(seen-m*(m+1)) / 2
	out := Apart{ShareAbove: above / float64(n) / float64(m), Exact: n+m <= countedGroups}
	if out.Exact {
		out.P = everySplit(doubled, m, seen)
	} else {
		out.P = bellSplit(doubled, n, m, above)
	}
	return out, nil
}

func everySplit(doubled []int, size, seen int) float64 {
	whole := 0
	for _, r := range doubled {
		whole += r
	}
	ways := make([][]float64, size+1)
	for i := range ways {
		ways[i] = make([]float64, whole+1)
	}
	ways[0][0] = 1
	for _, r := range doubled {
		for chosen := size; chosen > 0; chosen-- {
			for sum := whole; sum >= r; sum-- {
				ways[chosen][sum] += ways[chosen-1][sum-r]
			}
		}
	}
	all, below, above := 0.0, 0.0, 0.0
	for sum, n := range ways[size] {
		all += n
		if sum <= seen {
			below += n
		}
		if sum >= seen {
			above += n
		}
	}
	return min(1, 2*min(below, above)/all)
}

func bellSplit(doubled []int, n, m int, above float64) float64 {
	total, ties, count := float64(n+m), 0.0, map[int]float64{}
	for _, r := range doubled {
		count[r]++
	}
	for _, t := range count {
		ties += t*t*t - t
	}
	spread := math.Sqrt(float64(n) * float64(m) / 12 * (total + 1 - ties/(total*(total-1))))
	gap := math.Abs(above-float64(n)*float64(m)/2) - 0.5
	if spread == 0 || gap <= 0 {
		return 1
	}
	return math.Erfc(gap / spread / math.Sqrt2)
}

package stats

import (
	"cmp"
	"math"
	"math/rand/v2"
	"slices"
)

const (
	publishedDraws = 10_000
	ownDraws       = 200_000
	quickDraws     = 10_000
	enumerable     = 10
	deviations     = 5.0
	tail           = 0.025
)

type draw struct {
	mean, spread, weight float64
}

// Resamples holds the mean and the spread of many resamples of the independent values.
type Resamples struct {
	draws          []draw
	total          float64
	center, spread float64
	Exact          bool
}

// Resample enumerates every resample of up to 10 values and draws 200,000 at random above that.
func Resample(values []float64) Resamples {
	return resample(values, ownDraws)
}

// Sides says where the interval of the values can lie; it draws few resamples first and more only near the edge.
func Sides(values []float64, edge [2]float64) []Side {
	if len(values) > enumerable {
		if sides := resample(values, quickDraws).Sides(edge); len(sides) == 1 {
			return sides
		}
	}
	return Resample(values).Sides(edge)
}

func resample(values []float64, count int) Resamples {
	result := Resamples{center: mean(values), total: float64(count)}
	centered := make([]float64, len(values))
	squares := 0.0
	for i, value := range values {
		centered[i] = value - result.center
		squares += centered[i] * centered[i]
	}
	result.spread = spreadOf(0, squares, len(values))
	if len(values) <= enumerable {
		result.draws, result.Exact = enumerate(centered), true
		result.total = math.Pow(float64(len(values)), float64(len(values)))
		return result
	}
	random := repeatable(20, 26)
	result.draws = make([]draw, count)
	for i := range result.draws {
		total, squares := 0.0, 0.0
		for range centered {
			value := centered[random.IntN(len(centered))]
			total += value
			squares += value * value
		}
		result.draws[i] = draw{total / float64(len(values)), spreadOf(total, squares, len(values)), 1}
	}
	return result
}

func repeatable(first, second uint64) *rand.Rand {
	return rand.New(rand.NewPCG(first, second)) //nolint:gosec // The numbers must repeat on every run; they protect nothing.
}

func spreadOf(total, squares float64, n int) float64 {
	center := total / float64(n)
	variance := squares/float64(n) - center*center
	if variance <= 1e-12*squares || variance <= zero*zero {
		return 0
	}
	return math.Sqrt(variance)
}

func enumerate(values []float64) []draw {
	n := len(values)
	var draws []draw
	var choose func(item, left int, total, squares, weight float64)
	choose = func(item, left int, total, squares, weight float64) {
		value := values[item]
		if item == n-1 {
			for k := 1; k <= left; k++ {
				weight /= float64(k)
			}
			total += float64(left) * value
			squares += float64(left) * value * value
			draws = append(draws, draw{total / float64(n), spreadOf(total, squares, n), weight})
			return
		}
		for k := 0; k <= left; k++ {
			if k > 0 {
				weight /= float64(k)
			}
			choose(item+1, left-k, total+float64(k)*value, squares+float64(k)*value*value, weight)
		}
	}
	orders := 1.0
	for k := 2; k <= n; k++ {
		orders *= float64(k)
	}
	choose(0, n, 0, 0, orders)
	return draws
}

func (r Resamples) slack() float64 {
	if r.Exact {
		return 0
	}
	return deviations * math.Sqrt(tail*(1-tail)*(1.0/publishedDraws+1.0/r.total))
}

// Interval is a 95% interval in percent, with the span a seeded run may publish for each end.
type Interval struct {
	Low, High         float64
	LowSpan, HighSpan [2]float64
	Exact             bool
}

// PlainRedraw reads the ends at 2.5% and 97.5% of the resampled means.
func (r Resamples) PlainRedraw() Interval {
	points := make([]point, len(r.draws))
	for i, draw := range r.draws {
		points[i] = point{r.center + draw.mean, draw.weight}
	}
	small, large := r.tails(points)
	return Interval{
		Low: Percent(small[1]), High: Percent(large[1]), Exact: r.Exact,
		LowSpan:  [2]float64{Percent(small[0]), Percent(small[2])},
		HighSpan: [2]float64{Percent(large[2]), Percent(large[0])},
	}
}

// BootstrapT divides the error of each resample by its own spread, or by the original one when it has none.
func (r Resamples) BootstrapT() Interval {
	points := r.errors()
	if len(points) == 0 {
		center := Percent(r.center)
		both := [2]float64{center, center}
		return Interval{Low: center, High: center, LowSpan: both, HighSpan: both, Exact: true}
	}
	small, large := r.tails(points)
	end := func(distance float64) float64 { return Percent(r.center - distance*r.spread) }
	return Interval{
		Low: end(large[1]), High: end(small[1]), Exact: r.Exact,
		LowSpan:  [2]float64{end(large[0]), end(large[2])},
		HighSpan: [2]float64{end(small[2]), end(small[0])},
	}
}

type point struct {
	value, weight float64
}

func (r Resamples) errors() []point {
	if r.spread == 0 {
		return nil
	}
	points := make([]point, len(r.draws))
	for i, draw := range r.draws {
		spread := draw.spread
		if spread == 0 {
			spread = r.spread
		}
		points[i] = point{draw.mean / spread, draw.weight}
	}
	return points
}

func (r Resamples) tails(points []point) (small, large []float64) {
	slices.SortFunc(points, func(a, b point) int { return cmp.Compare(a.value, b.value) })
	small = r.beyond(points)
	slices.Reverse(points)
	return small, r.beyond(points)
}

func (r Resamples) beyond(points []point) []float64 {
	slack := r.slack()
	var ends []float64
	reached := 0.0
	for _, point := range points {
		reached += point.weight
		for len(ends) < 3 && reached > (tail+slack*float64(len(ends)-1))*r.total {
			ends = append(ends, point.value)
		}
	}
	return ends
}

// Side says where the whole interval lies: -1 below zero, 1 above, 0 neither.
type Side int

// Sides returns the possible positions of the interval; more than one means it depends on the seed.
// An end between the two places of the edge is shown as 0.0%, so the interval touches zero there.
func (r Resamples) Sides(edge [2]float64) []Side {
	points := r.errors()
	if len(points) == 0 {
		switch {
		case r.center < edge[0]:
			return []Side{-1}
		case r.center > edge[1]:
			return []Side{1}
		}
		return []Side{0}
	}
	below, above := 0.0, 0.0
	for _, point := range points {
		if point.value <= (r.center-edge[0])/r.spread {
			below += point.weight
		}
		if point.value >= (r.center-edge[1])/r.spread {
			above += point.weight
		}
	}
	slack := r.slack()
	for _, side := range []struct {
		side  Side
		other float64
	}{{-1, below}, {1, above}} {
		if side.other <= (tail-slack)*r.total {
			return []Side{side.side}
		}
		if side.other <= (tail+slack)*r.total {
			return []Side{side.side, 0}
		}
	}
	return []Side{0}
}

package stats

import (
	"math"
	"slices"
)

// StudentT is the value that a Student t variable stays below with the given probability, which must be at least 0.5.
func StudentT(probability, degrees float64) float64 {
	low, high := 0.0, 1.0
	for studentBelow(high, degrees) < probability {
		high *= 2
	}
	for range 100 {
		middle := (low + high) / 2
		if studentBelow(middle, degrees) < probability {
			low = middle
		} else {
			high = middle
		}
	}
	return (low + high) / 2
}

func studentBelow(t, degrees float64) float64 {
	return 1 - incompleteBeta(degrees/(degrees+t*t), degrees/2, 0.5)/2
}

func incompleteBeta(x, a, b float64) float64 {
	if x <= 0 || x >= 1 {
		return min(1, max(0, x))
	}
	if x > (a+1)/(a+b+2) {
		return 1 - incompleteBeta(1-x, b, a)
	}
	whole, _ := math.Lgamma(a + b)
	left, _ := math.Lgamma(a)
	right, _ := math.Lgamma(b)
	return math.Exp(whole-left-right+a*math.Log(x)+b*math.Log1p(-x)) / a * continued(x, a, b)
}

func continued(x, a, b float64) float64 {
	const enough = 1e-15
	c, d := 1.0, 1/(1-(a+b)*x/(a+1))
	f := d
	for i := 1; i < 10_000; i++ {
		m := float64(i)
		for _, numerator := range [2]float64{
			m * (b - m) * x / ((a + 2*m - 1) * (a + 2*m)),
			-(a + m) * (a + b + m) * x / ((a + 2*m) * (a + 2*m + 1)),
		} {
			d = 1 / (1 + numerator*d)
			c = 1 + numerator/c
			f *= c * d
		}
		if math.Abs(c*d-1) < enough {
			return f
		}
	}
	return f
}

// Typical is the change in percent that the mean of some logarithms stands for, and its interval from FewestItems on.
func Typical(logs []float64) (change *float64, ci *[2]float64) {
	if len(logs) == 0 {
		return nil, nil
	}
	sorted := slices.Sorted(slices.Values(logs))
	center := percent(math.Exp(mean(sorted)))
	if len(sorted) >= FewestItems {
		low, high := interval(sorted, seed, resamples)
		ci = &[2]float64{percent(low), percent(high)}
	}
	return &center, ci
}

// Mean is the average of the values.
func Mean(values []float64) float64 { return mean(values) }

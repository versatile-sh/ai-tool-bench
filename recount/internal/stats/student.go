package stats

import "math"

// StudentPoint returns the 97.5% point of the Student t distribution.
func StudentPoint(freedom int) float64 {
	low, high := 0.0, 13.0
	for range 60 {
		if middle := (low + high) / 2; studentWithin(middle, float64(freedom)) < 0.475 {
			low = middle
		} else {
			high = middle
		}
	}
	return low
}

func studentWithin(end, freedom float64) float64 {
	const steps = 2000
	above, _ := math.Lgamma((freedom + 1) / 2)
	below, _ := math.Lgamma(freedom / 2)
	scale := math.Exp(above-below) / math.Sqrt(freedom*math.Pi)
	width, sum := end/steps, 0.0
	for i := 0; i <= steps; i++ {
		factor := 2.0
		if i == 0 || i == steps {
			factor = 1
		} else if i%2 == 1 {
			factor = 4
		}
		x := float64(i) * width
		sum += factor * math.Pow(1+x*x/freedom, -(freedom+1)/2)
	}
	return scale * sum * width / 3
}

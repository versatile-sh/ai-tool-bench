// Package weigh joins quality, price and time of whole jobs to one number, or says why it must not; the rule is docs/WEIGHTS.md.
package weigh

import (
	"math"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
	"github.com/versatile-sh/ai-tool-bench/internal/stats"
)

const (
	quality = 0.5
	price   = 0.3
	time    = 0.2
)

// Library is the evidence of one library: its checked runs, and ln(with the tool / alone) of price and time with the model per job.
type Library struct {
	Alone, Tool result.Count
	Price, Time []float64
}

// Together weighs every library alone and gives the mean over the libraries, with the parts beside it.
func Together(libraries []Library) *result.Weighted {
	var all, attempts, prices, times []float64
	for _, one := range libraries {
		q, p, t := math.Log(right(one.Alone)/right(one.Tool)), stats.Mean(one.Price), stats.Mean(one.Time)
		attempts, prices, times = append(attempts, q), append(prices, p), append(times, t)
		all = append(all, float64(quality*q)+float64(price*p)+float64(time*t))
	}
	out := &result.Weighted{Independent: len(libraries)}
	out.ChangePct, out.CI95Pct = stats.Typical(all)
	out.AttemptsPct, _ = stats.Typical(attempts)
	out.PricePct, _ = stats.Typical(prices)
	out.TimePct, _ = stats.Typical(times)
	return out
}

func right(c result.Count) float64 {
	return (float64(c.Passed) + 0.5) / (float64(c.Total) + 1)
}

package choice

import (
	"fmt"
	"math"
	"slices"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
	"github.com/versatile-sh/ai-tool-bench/internal/stats"
)

func kinds(of result.Result, c result.Comparison, metric string) []result.Kind {
	if of.Function == "" {
		return nil
	}
	var all []result.Kind
	var chances []float64
	var asked []int
	for _, group := range c.Groups {
		k := result.Kind{Name: group.Key, State: result.Off}
		for _, item := range of.Items {
			if item.Group != group.Key {
				continue
			}
			k.Items++
			values, _ := item.Metrics.Get(metric)
			before, _ := values.Get(c.Against)
			after, _ := values.Get(c.Arm)
			if before != nil && after != nil && *after < *before {
				k.Better++
			}
		}
		if k.Items == 0 {
			continue
		}
		read, _ := group.Value.Metrics.Get(metric)
		k.Examples = read.Independent
		if read.Effect != nil {
			k.ChangePct, k.CI95Pct = &read.GeomeanChangePct, read.CI95Pct
		}
		if p, tested := stats.Chance(result.Comparison{Metrics: group.Value.Metrics}); tested {
			if stats.Said(read.Verdict, "smaller", "") == "" {
				p = 1
			}
			chances, asked = append(chances, p), append(asked, len(all))
		}
		all = append(all, k)
	}
	for i, corrected := range stats.Holm(chances) {
		all[asked[i]].CorrectedP = &corrected
	}
	return all
}

func kindState(k result.Kind, whole string) string {
	if whole == result.On && k.CorrectedP != nil && stats.Survives(*k.CorrectedP) {
		return result.On
	}
	return result.Off
}

func rounded(k []result.Kind) []result.Kind {
	k = slices.Clone(k)
	for i := range k {
		if k[i].CorrectedP != nil {
			shown := math.Round(*k[i].CorrectedP*1e4) / 1e4
			k[i].CorrectedP = &shown
		}
	}
	return k
}

func (r *row) soFar() string {
	if r.ChangePct == nil {
		return "There is no number yet."
	}
	return fmt.Sprintf("So far: %+.1f%% in %s against %s, in %d independent examples.", *r.ChangePct, r.Metric, r.Against, r.Examples)
}

package engine

import (
	"slices"

	"github.com/versatile-sh/ai-tool-bench/internal/manifest"
	"github.com/versatile-sh/ai-tool-bench/internal/result"
	"github.com/versatile-sh/ai-tool-bench/internal/stats"
)

const wholeJobs = "Whole jobs"

var (
	costs     = []string{"cost", "cost in dollars"}
	times     = []string{"latency in ms", "total time in ms"}
	allTokens = []string{"all tokens"}
	inAndOut  = []string{"input tokens", "output tokens"}
	tokenKind = []string{"fresh input tokens", "tokens stored in the cache", "tokens read from the cache", "output tokens"}
)

func (r *Bench) perRight(items []result.Item, p manifest.Pair) result.Ordered[result.PerRight] {
	at := slices.IndexFunc(r.Metrics, func(m result.Metric) bool { return m.YesNo })
	if r.Harness.Board != wholeJobs || at < 0 {
		return nil
	}
	var out result.Ordered[result.PerRight]
	for _, one := range []struct {
		name  string
		parts []string
	}{{"tokens", r.tokenMetrics()}, {"cost", r.measured(costs)}, {"time", r.measured(times)}} {
		if len(one.parts) == 0 {
			continue
		}
		spent := make([]stats.Spent, len(items))
		for i, item := range items {
			counts, _ := item.Outcomes.Get(r.Metrics[at].Name)
			spent[i].Family = item.Family
			spent[i].Checks.Reference, _ = counts.Get(p.Against)
			spent[i].Checks.Candidate, _ = counts.Get(p.Arm)
			spent[i].Reference = summed(item, one.parts, p.Against)
			spent[i].Candidate = summed(item, one.parts, p.Arm)
		}
		out.Set(one.name, stats.PerRight(spent))
	}
	return out
}

func (r *Bench) tokenMetrics() []string {
	if whole := r.measured(allTokens); len(whole) > 0 {
		return whole
	}
	for _, parts := range [][]string{inAndOut, tokenKind} {
		if found := r.measured(parts); len(found) == len(parts) {
			return found
		}
	}
	return nil
}

func (r *Bench) measured(names []string) []string {
	var found []string
	for _, name := range names {
		if slices.ContainsFunc(r.Metrics, func(m result.Metric) bool { return m.Name == name }) {
			found = append(found, name)
		}
	}
	return found
}

func summed(item result.Item, metrics []string, arm string) *float64 {
	var sum float64
	for _, name := range metrics {
		values, repeated := item.Means.Get(name)
		if !repeated {
			values, _ = item.Metrics.Get(name)
		}
		value, _ := values.Get(arm)
		if value == nil {
			return nil
		}
		sum += *value
	}
	return &sum
}

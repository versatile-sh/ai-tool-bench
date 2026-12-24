package engine

import (
	"math"
	"slices"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
	"github.com/versatile-sh/ai-tool-bench/internal/weigh"
)

var modelTime = []string{"time waiting for the model in ms"}

func (r *Bench) weigh(out *result.Result) {
	if r.Harness.Board != result.WholeJobs {
		return
	}
	for i := range out.Comparisons {
		c := &out.Comparisons[i]
		tool := slices.ContainsFunc(r.Arms, func(a result.Arm) bool { return a.Name == c.Arm && a.Role == "candidate" })
		if tool && c.Against == r.Baseline() {
			c.Weighted = r.together(out.Items, *c)
		}
	}
}

func (r *Bench) together(items []result.Item, c result.Comparison) *result.Weighted {
	for _, o := range c.Outcomes {
		if !o.Value.Candidate.Promise && o.Value.Verdict == result.QualityWorse {
			return &result.Weighted{Withheld: result.LosesQuality}
		}
	}
	at := slices.IndexFunc(r.Metrics, func(m result.Metric) bool { return m.YesNo })
	price, time := r.measured(costs), r.measured(modelTime)
	switch {
	case at < 0:
		return &result.Weighted{Withheld: result.PartMissing + "quality"}
	case len(price) == 0:
		return &result.Weighted{Withheld: result.PartMissing + "price"}
	case len(time) == 0:
		return &result.Weighted{Withheld: result.PartMissing + "time"}
	}
	var libraries result.Ordered[weigh.Library]
	for _, item := range items {
		checks, _ := item.Outcomes.Get(r.Metrics[at].Name)
		alone, _ := checks.Get(c.Against)
		tool, _ := checks.Get(c.Arm)
		if alone == nil || tool == nil || alone.Total == 0 || tool.Total == 0 {
			return &result.Weighted{Withheld: result.PartMissing + "quality of " + item.ID}
		}
		paid, priced := change(item, price[0], c)
		took, timed := change(item, time[0], c)
		if !priced || !timed {
			return &result.Weighted{Withheld: result.PartMissing + "price or time of " + item.ID}
		}
		name := item.Family
		if name == "" {
			name = "\x00" + item.ID
		}
		one, _ := libraries.Get(name)
		one.Alone.Passed, one.Alone.Total = one.Alone.Passed+alone.Passed, one.Alone.Total+alone.Total
		one.Tool.Passed, one.Tool.Total = one.Tool.Passed+tool.Passed, one.Tool.Total+tool.Total
		one.Price, one.Time = append(one.Price, paid), append(one.Time, took)
		libraries.Set(name, one)
	}
	all := make([]weigh.Library, len(libraries))
	for i, e := range libraries {
		all[i] = e.Value
	}
	return weigh.Together(all)
}

func change(item result.Item, metric string, c result.Comparison) (float64, bool) {
	values, _ := item.Metrics.Get(metric)
	before, _ := values.Get(c.Against)
	after, _ := values.Get(c.Arm)
	if before == nil || after == nil || *before <= 0 || *after <= 0 {
		return 0, false
	}
	return math.Log(*after / *before), true
}

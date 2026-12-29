package engine

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"

	"github.com/versatile-sh/ai-tool-bench/internal/manifest"
	"github.com/versatile-sh/ai-tool-bench/internal/result"
	"github.com/versatile-sh/ai-tool-bench/internal/stats"
)

func (r *Bench) runsOf(id string, cells map[cell][]entry) (*result.Runs, error) {
	out := &result.Runs{}
	known := map[cell]entry{}
	for _, arm := range r.Arms {
		for _, e := range cells[cell{id, key(arm)}] {
			run := e.text(r.Source.RunField)
			if _, twice := known[cell{run, arm.Name}]; twice || run == "" {
				return nil, fmt.Errorf("%s: %s: run %q must be there once", id, arm.Name, run)
			}
			known[cell{run, arm.Name}] = e
			if !slices.Contains(out.Labels, run) {
				out.Labels = append(out.Labels, run)
			}
		}
	}
	slices.SortFunc(out.Labels, func(a, b string) int { return cmp.Or(cmp.Compare(len(a), len(b)), cmp.Compare(a, b)) })
	for _, spec := range r.Metrics {
		var sides result.Ordered[[]*float64]
		for _, arm := range r.Arms {
			values := make([]*float64, len(out.Labels))
			for i, run := range out.Labels {
				text := known[cell{run, arm.Name}].text(spec.Field)
				if !spec.YesNo {
					values[i] = parse(text)
					continue
				}
				if text == "" {
					continue
				}
				yes, err := strconv.ParseBool(text)
				if err != nil {
					return nil, fmt.Errorf("%s: %s: %s: %q is not a yes or no of one run", id, arm.Name, spec.Name, text)
				}
				values[i] = new(0.0)
				if yes {
					*values[i] = 1
				}
			}
			sides.Set(arm.Name, values)
		}
		out.Values.Set(spec.Name, sides)
	}
	return out, nil
}

func (r *Bench) average(item *result.Item) {
	if item.Runs == nil {
		return
	}
	item.Means = nil
	for _, spec := range r.Metrics {
		if spec.YesNo {
			continue
		}
		var averages result.Ordered[*float64]
		sides, _ := item.Runs.Values.Get(spec.Name)
		for _, side := range sides {
			var values []float64
			for i, value := range side.Value {
				if onEverySide(sides, i) {
					values = append(values, *value)
				}
			}
			if len(values) == 0 {
				averages.Set(side.Key, nil)
				continue
			}
			averages.Set(side.Key, new(stats.Mean(values)))
		}
		item.Metrics.Set(spec.Name, averages)
	}
}

func onEverySide(sides result.Ordered[[]*float64], run int) bool {
	return !slices.ContainsFunc(sides, func(side result.Entry[[]*float64]) bool {
		return run >= len(side.Value) || side.Value[run] == nil || *side.Value[run] < 0
	})
}

func eachRun(items []result.Item, metric string, p manifest.Pair, use func(item result.Item, reference, candidate *float64, shared bool)) {
	for _, item := range items {
		if item.Runs == nil {
			continue
		}
		sides, _ := item.Runs.Values.Get(metric)
		before, _ := sides.Get(p.Against)
		after, _ := sides.Get(p.Arm)
		for i := range min(len(before), len(after)) {
			use(item, before[i], after[i], onEverySide(sides, i))
		}
	}
}

func used(items []result.Item, metric string, p manifest.Pair) []stats.Used {
	var out []stats.Used
	eachRun(items, metric, p, func(item result.Item, reference, candidate *float64, shared bool) {
		one := stats.Used{Job: item.ID, Family: item.Family}
		if shared {
			one.Reference, one.Candidate = reference, candidate
		}
		out = append(out, one)
	})
	return out
}

func judgedRuns(items []result.Item, metric string, p manifest.Pair) []stats.Judged {
	yes := func(v *float64) *bool {
		if v == nil {
			return nil
		}
		return new(*v > 0)
	}
	var out []stats.Judged
	eachRun(items, metric, p, func(item result.Item, reference, candidate *float64, _ bool) {
		out = append(out, stats.Judged{Job: item.ID, Family: item.Family, Reference: yes(reference), Candidate: yes(candidate)})
	})
	return out
}

func (r *Bench) counts(value *float64) bool {
	return usable(value) || value != nil && *value == 0 && r.Source.RunField != ""
}

func (r *Bench) paired(items []result.Item, spec result.Metric, p manifest.Pair, stress bool) result.Paired {
	if r.Source.RunField == "" {
		return stats.Compare(pairsOf(items, spec.Name, p), spec.Better, r.SmallestChange, stress)
	}
	out := stats.CompareRuns(used(items, spec.Name, p), spec.Better, r.SmallestChange, stress)
	if out.Effect != nil && !spec.Asked() {
		out.Verdict, out.MostOnly, out.Checks.TookAway = result.NotAsked, false, ""
	}
	return out
}

func checked(items []result.Item, spec result.Metric, p manifest.Pair) result.Quality {
	out := stats.OutcomeOfPairs(judgedRuns(items, spec.Name, p), stats.MarginPoints)
	if !spec.Asked() {
		out.Verdict, out.Pairs.Alone = result.NotAsked, result.NotAsked
	}
	out.Pairs.AskedLate = spec.AskedLate
	return out
}

package engine

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"

	"github.com/versatile-sh/ai-tool-bench/internal/manifest"
	"github.com/versatile-sh/ai-tool-bench/internal/measure"
	"github.com/versatile-sh/ai-tool-bench/internal/result"
	"github.com/versatile-sh/ai-tool-bench/internal/stats"
)

const visible = result.Visible

var afterCut = map[string]string{
	measure.AfterHostCut: "information in the first 30,000 characters",
	measure.AfterPreview: "information in the preview",
}

func (r *Bench) examples(rows []row) error {
	named := []string{r.Harness.Example}
	for _, e := range r.Exhibits {
		if e.Item != "" {
			named = append(named, e.Item)
		}
	}
	for _, id := range named {
		if !slices.ContainsFunc(rows, func(one row) bool { return one.ID == id }) {
			return fmt.Errorf("the example %q is not one of the items", id)
		}
	}
	return nil
}

func (r *Bench) exhibits(ctx context.Context, evidence Evidence) ([]result.Exhibit, error) {
	texts, err := each(ctx, r.Exhibits, func(ctx context.Context, e manifest.Exhibit) (string, error) {
		text, code, err := r.stable(ctx, job{command: e.Run})
		if err == nil && code != 0 {
			err = fmt.Errorf("exit %d: %.200s", code, text)
		}
		if err == nil && blank(text) {
			err = errors.New("the command printed nothing")
		}
		if err != nil {
			return "", fmt.Errorf("exhibit %q: %w", e.Title, err)
		}
		return text, nil
	})
	if err != nil {
		return nil, err
	}
	out := make([]result.Exhibit, len(texts))
	for i, e := range r.Exhibits {
		published := evidence.add("exhibit-"+strconv.Itoa(i+1)+".txt", texts[i])
		out[i] = result.Exhibit{Title: e.Title, Item: e.Item, Source: e.Source, Run: e.Run, Text: published}
	}
	return out, nil
}

func (r *Bench) outcomes(items []result.Item, p manifest.Pair) result.Ordered[result.Quality] {
	var out result.Ordered[result.Quality]
	if arm, against := countFacts(items, p.Arm), countFacts(items, p.Against); arm != nil {
		out.Set(visible, stats.Shown(against.Count(), arm.Count(), shared(items, everything, p)))
	}
	for _, e := range r.answered(items, p) {
		out.Set(e.Key, e.Value)
	}
	r.addPromises(&out, items, p)
	for _, spec := range r.Metrics {
		if arm, against := seen(items, spec.Name, p.Arm), seen(items, spec.Name, p.Against); arm.Total > 0 {
			out.Set(afterCut[spec.Name], stats.Shown(against, arm, shared(items, spec.Name, p)))
		}
		if !spec.YesNo {
			continue
		}
		if r.Source.RunField != "" {
			out.Set(spec.Name, checked(items, spec, p))
			continue
		}
		pairs := make([]stats.CountPair, len(items))
		for i, item := range items {
			counts, _ := item.Outcomes.Get(spec.Name)
			pairs[i].Reference, _ = counts.Get(p.Against)
			pairs[i].Candidate, _ = counts.Get(p.Arm)
		}
		out.Set(spec.Name, stats.Outcome(pairs, stats.MarginPoints))
	}
	return out
}

func seen(items []result.Item, metric, arm string) result.Count {
	var sum result.Count
	for _, item := range items {
		counts, _ := item.FactsAfterCut.Get(metric)
		wanted, _ := counts.Get("wanted")
		kept, _ := counts.Get(arm)
		sum.Total += wanted
		sum.Passed += kept
	}
	return sum
}

func shared(items []result.Item, view string, p manifest.Pair) int {
	sum := 0
	for _, item := range items {
		counts, _ := item.FactsShared.Get(view)
		both, _ := counts.Get(versus(p))
		sum += both
	}
	return sum
}

func (r *Bench) standings(items []result.Item) []result.Standing {
	out := make([]result.Standing, len(r.Arms))
	for i, arm := range r.Arms {
		out[i] = result.Standing{Arm: arm.Name, Role: arm.Role}
		if facts := countFacts(items, arm.Name); facts != nil {
			out[i].Quality.Set(visible, stats.Complete(facts.Count()))
		}
		for _, check := range r.Answers {
			out[i].Quality.Set(check.Name, stats.Complete(answersOf(items, check.Name, arm.Name)))
		}
		out[i].Named = r.named(items, arm.Name)
		for _, one := range r.promised(items) {
			if one.Arm == arm.Name && one.Total > 0 {
				kept := stats.Complete(one.Count)
				kept.Promise = true
				out[i].Quality.Set(one.Name, kept)
			}
		}
		for _, spec := range r.Metrics {
			if own := seen(items, spec.Name, arm.Name); own.Total > 0 {
				out[i].Quality.Set(afterCut[spec.Name], stats.Complete(own))
			}
			if !spec.YesNo {
				out[i].Scores.Set(spec.Name, r.score(items, spec, arm.Name))
			} else if sum := r.passed(items, spec.Name, arm.Name); sum.Total > 0 {
				out[i].Quality.Set(spec.Name, stats.Sampled(sum))
			}
		}
	}
	return out
}

func (r *Bench) passed(items []result.Item, metric, arm string) result.Count {
	var sum result.Count
	for _, item := range items {
		counts, _ := item.Outcomes.Get(metric)
		if slices.ContainsFunc(counts, func(e result.Entry[*result.Count]) bool { return e.Value == nil }) {
			continue
		}
		if own, _ := counts.Get(arm); own != nil {
			sum.Passed += own.Passed
			sum.Total += own.Total
		}
	}
	return sum
}

func (r *Bench) score(items []result.Item, spec result.Metric, arm string) result.Score {
	var values []float64
	var shared []result.Item
	for _, item := range items {
		all, _ := item.Metrics.Get(spec.Name)
		own, measured := all.Get(arm)
		if !measured || slices.ContainsFunc(all, func(e result.Entry[*float64]) bool { return !r.counts(e.Value) }) {
			continue
		}
		values, shared = append(values, *own), append(shared, item)
	}
	if len(values) == 0 {
		return result.Score{}
	}
	sum := 0.0
	for _, v := range values {
		sum += v
	}
	at := func(share float64) float64 { return round(stats.Percentile(values, share), 4) }
	out := result.Score{
		N: len(values), Total: round(sum, 4), Mean: round(sum/float64(len(values)), 4),
		Min: at(0), P25: at(0.25), Median: round(stats.Median(values), 4), P75: at(0.75), P90: at(0.9), Max: at(1),
	}
	if base := r.Baseline(); arm != base {
		change := r.paired(shared, spec, manifest.Pair{Arm: arm, Against: base}, false)
		out.OnlyTotals = change.OnlyTotals
		if change.Effect != nil {
			out.ChangePct, out.CI95Pct = &change.GeomeanChangePct, change.CI95Pct
		}
	}
	return out
}

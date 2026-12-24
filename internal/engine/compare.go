package engine

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"

	"github.com/versatile-sh/ai-tool-bench/internal/manifest"
	"github.com/versatile-sh/ai-tool-bench/internal/measure"
	"github.com/versatile-sh/ai-tool-bench/internal/result"
	"github.com/versatile-sh/ai-tool-bench/internal/stats"
)

func (r *Bench) compare(items []result.Item) []result.Comparison {
	out := make([]result.Comparison, len(r.Comparisons))
	for i, p := range r.Comparisons {
		c := result.Comparison{Arm: p.Arm, Against: p.Against, Thesis: p.Thesis, Main: p.Main, Facts: countFacts(items, p.Arm), FactsByKind: countKinds(items, p.Arm), Outcomes: r.outcomes(items, p)}
		for n, spec := range r.Metrics {
			if !spec.YesNo {
				c.Metrics.Set(spec.Name, r.paired(items, spec, p, n == 0))
			}
		}
		with, without, outcome := r.judged(items, p)
		c.ExitCodesPreserved = sameExits(items, p)
		c.PerRightResult = r.perRight(items, p)
		c.Groups = r.groups(items, p)
		if r.sized(with, p) && r.sized(without, p) {
			c.Groups.Set("with "+outcome, r.group(with, p))
			c.Groups.Set("without "+outcome, r.group(without, p))
		}
		out[i] = c
	}
	return out
}

func (r *Bench) see(out *result.Result) {
	for i, p := range r.Comparisons {
		c, first := &out.Comparisons[i], r.Metrics[0]
		level := stats.Level(*out, *c)
		if r.Source.RunField == "" {
			c.Metrics[0].Value.VisiblePct = stats.Visible(pairsOf(out.Items, first.Name, p), first.Better, r.SmallestChange, level)
		} else {
			c.Metrics[0].Value.VisiblePct = stats.VisibleInRuns(used(out.Items, first.Name, p), first.Better, r.SmallestChange, level)
		}
	}
}

func (r *Bench) groups(items []result.Item, p manifest.Pair) result.Ordered[result.Group] {
	var members result.Ordered[[]result.Item]
	for _, item := range items {
		if item.Group != "" {
			some, _ := members.Get(item.Group)
			members.Set(item.Group, append(some, item))
		}
	}
	var out result.Ordered[result.Group]
	for _, e := range members {
		out.Set(e.Key, r.group(e.Value, p))
	}
	return out
}

func (r *Bench) group(items []result.Item, p manifest.Pair) result.Group {
	g := result.Group{Facts: countFacts(items, p.Arm), Answers: r.answered(items, p)}
	for _, spec := range r.Metrics {
		if !spec.YesNo {
			g.Metrics.Set(spec.Name, r.paired(items, spec, p, false))
		}
	}
	return g
}

func (r *Bench) judged(items []result.Item, p manifest.Pair) (with, without []result.Item, outcome string) {
	at := slices.IndexFunc(r.Metrics, func(m result.Metric) bool { return m.YesNo })
	hasFacts := slices.ContainsFunc(items, func(i result.Item) bool { return i.Facts != nil })
	switch {
	case hasFacts:
		outcome = visible
	case len(r.Answers) > 0:
		outcome = r.Answers[0].Name
	case at >= 0:
		outcome = r.Metrics[at].Name
	default:
		return items, nil, ""
	}
	for _, item := range items {
		counts, _ := item.Outcomes.Get(outcome)
		arm, _ := counts.Get(p.Arm)
		against, _ := counts.Get(p.Against)
		_, answered := item.AnswersShown.Get(outcome)
		if item.Facts != nil || answered || (arm != nil && against != nil) {
			with = append(with, item)
		} else {
			without = append(without, item)
		}
	}
	return with, without, outcome
}

func (r *Bench) sized(items []result.Item, p manifest.Pair) bool {
	return slices.ContainsFunc(pairsOf(items, r.Metrics[0].Name, p), func(pair stats.Pair) bool {
		return usable(pair.Reference) && usable(pair.Candidate)
	})
}

func usable(value *float64) bool { return value != nil && *value > 0 }

func pairsOf(items []result.Item, metric string, p manifest.Pair) []stats.Pair {
	pairs := make([]stats.Pair, len(items))
	for i, item := range items {
		values, _ := item.Metrics.Get(metric)
		pairs[i].Family = item.Family
		pairs[i].Reference, _ = values.Get(p.Against)
		pairs[i].Candidate, _ = values.Get(p.Arm)
	}
	return pairs
}

func countKinds(items []result.Item, arm string) result.Ordered[result.Facts] {
	var sums result.Ordered[result.Facts]
	for _, item := range items {
		for _, kind := range item.FactsByKind {
			sum, _ := sums.Get(kind.Key)
			kept, _ := kind.Value.Get(arm)
			wanted, _ := kind.Value.Get("wanted")
			sums.Set(kind.Key, result.Facts{Kept: sum.Kept + kept, Wanted: sum.Wanted + wanted})
		}
	}
	return sums
}

func countFacts(items []result.Item, arm string) *result.Facts {
	var sum *result.Facts
	for _, item := range items {
		if item.Facts == nil {
			continue
		}
		if sum == nil {
			sum = &result.Facts{}
		}
		kept, _ := item.Facts.Get(arm)
		wanted, _ := item.Facts.Get("wanted")
		sum.Kept += kept
		sum.Wanted += wanted
	}
	return sum
}

func sameExits(items []result.Item, p manifest.Pair) *int {
	var same *int
	for _, item := range items {
		if item.ExitCodes == nil {
			continue
		}
		if same == nil {
			same = new(int)
		}
		arm, _ := item.ExitCodes.Get(p.Arm)
		against, _ := item.ExitCodes.Get(p.Against)
		if arm == against {
			*same++
		}
	}
	return same
}

func (r *Bench) overhead(ctx context.Context) ([]result.Overhead, error) {
	out, err := each(ctx, r.Overhead, func(ctx context.Context, spec manifest.Overhead) (result.Overhead, error) {
		text, code, err := r.stable(ctx, job{command: spec.Run, stdin: spec.Stdin})
		if err == nil && code != 0 {
			err = fmt.Errorf("exit %d: %.200s", code, text)
		}
		if err == nil {
			text, err = dig(text, spec.JSONPath)
		}
		if err == nil && blank(text) {
			err = errors.New("the command printed nothing")
		}
		if err != nil {
			return result.Overhead{}, fmt.Errorf("overhead %q: %w", spec.Name, err)
		}
		return result.Overhead{Name: spec.Name, Per: spec.Per, Tokens: tokens(text)}, nil
	})
	return out, err
}

func tokens(text string) int {
	count, _ := measure.Builtin("tokens", text)
	return int(count)
}

func dig(text string, path []string) (string, error) {
	if len(path) == 0 {
		return text, nil
	}
	raw := json.RawMessage(text)
	for _, step := range path {
		var level map[string]json.RawMessage
		if err := json.Unmarshal(raw, &level); err != nil {
			return "", fmt.Errorf("json_path %s: %w", step, err)
		}
		raw = level[step]
	}
	var found string
	if err := json.Unmarshal(raw, &found); err != nil {
		return "", fmt.Errorf("json_path does not lead to a text: %w", err)
	}
	return found, nil
}

func round(value float64, decimals int) float64 {
	near, err := strconv.ParseFloat(strconv.FormatFloat(value, 'f', decimals, 64), 64)
	if err != nil || near == 0 {
		return 0
	}
	return near
}

func find(comparisons []result.Comparison, arm, against string) result.Comparison {
	for _, c := range comparisons {
		if c.Arm == arm && c.Against == against {
			return c
		}
	}
	return result.Comparison{}
}

func recompute(claims []manifest.Claim, comparisons []result.Comparison) ([]result.Claim, error) {
	out := make([]result.Claim, len(claims))
	for i, c := range claims {
		found, _ := find(comparisons, c.Arm, c.Against).Metrics.Get(c.Metric)
		got, err := statistic(found, c.Stat)
		if err != nil {
			return nil, fmt.Errorf("claim about %s: %w", c.Arm, err)
		}
		out[i] = result.Claim{
			Arm: c.Arm, Against: c.Against, Metric: c.Metric, Stat: c.Stat, Published: c.Published, Tolerance: c.Tolerance,
			Where: c.Where, Recomputed: got, Matches: math.Abs(got-c.Published) <= c.Tolerance,
		}
	}
	return out, nil
}

func statistic(p result.Paired, name string) (float64, error) {
	raw, err := json.Marshal(p)
	if err != nil {
		return 0, err
	}
	var all map[string]any
	if err := json.Unmarshal(raw, &all); err != nil {
		return 0, err
	}
	value, known := all[name].(float64)
	if !known {
		return 0, fmt.Errorf("there is no number %q", name)
	}
	return value, nil
}

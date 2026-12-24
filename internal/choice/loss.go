package choice

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
	"github.com/versatile-sh/ai-tool-bench/internal/stats"
)

func (r *row) accept(results []result.Result) bool {
	parts := named(r.against)
	if parts == nil || wholeJob(r.arm) {
		return false
	}
	if _, _, lost := wholeJobs(results, r.arm); lost != "" {
		return false
	}
	for of, c := range recorded(results, r.arm) {
		if price := cheaper(of, c); price != nil {
			r.WholeJobs, r.Saving, r.Loss = of.ID, price, &result.Loss{Words: words(parts), Parts: parts}
			return true
		}
	}
	return false
}

func (r *row) only(rows []*row) bool {
	return !slices.ContainsFunc(rows, func(other *row) bool {
		return other != r && other.Function != "" && other.Pasted == "" && sameWay(other.arm, r.arm)
	})
}

func (r *row) offer() string {
	return fmt.Sprintf("Won with a named loss: %s. Whole jobs with Claude cost %.1f%% less in %d independent examples, and their quality held. That is recorded for these jobs only: %s. The recording is \"%s\".",
		r.Loss.Words, -r.Saving.ChangePct, r.Saving.Examples, r.Saving.Jobs, r.Saving.Title)
}

func cheaper(r *result.Result, c result.Comparison) *result.Saving {
	price, _ := c.Metrics.Get(dollars)
	if r.FirstPart || r.NoSaving != "" || !answers(c) || !lossless(c) || r.Harness.Tasks == "" ||
		price.Effect == nil || stats.Said(price.Verdict, "cheaper", "") == "" || price.Stress == nil || !price.Stress.Robust {
		return nil
	}
	return &result.Saving{
		Test: r.ID, Title: r.Title, Jobs: r.Harness.Tasks,
		Metric: dollars, ChangePct: price.GeomeanChangePct, CI95Pct: price.CI95Pct, TotalChangePct: price.TotalChangePct, Examples: price.Independent,
	}
}

func named(c result.Comparison) []result.Lost {
	for _, o := range c.Outcomes {
		if o.Key != result.Visible && !o.Value.Candidate.Promise && (o.Value.Verdict == result.QualityWorse || o.Value.Verdict == result.QualityNotProven) {
			return nil
		}
	}
	if c.Facts == nil {
		return nil
	}
	var parts []result.Lost
	open := c.Wanted - c.Kept
	for _, kind := range c.FactsByKind {
		if gone := kind.Value.Wanted - kind.Value.Kept; gone > 0 {
			parts = append(parts, result.Lost{Kind: kind.Key, Lost: gone, Of: kind.Value.Wanted})
			open -= gone
		}
	}
	if open != 0 {
		return nil
	}
	slices.SortStableFunc(parts, func(a, b result.Lost) int { return b.Lost*a.Of - a.Lost*b.Of })
	return parts
}

func words(parts []result.Lost) string {
	said := make([]string, len(parts))
	for i, p := range parts {
		said[i] = fmt.Sprintf("%s of %s %s", thousands(p.Lost), thousands(p.Of), p.Kind)
	}
	last := len(said) - 1
	if last > 0 {
		said = []string{strings.Join(said[:last], ", ") + " and " + said[last]}
	}
	return said[0] + " are missing"
}

func thousands(n int) string {
	text := strconv.Itoa(n)
	for at := len(text) - 3; at > 0; at -= 3 {
		text = text[:at] + "," + text[at:]
	}
	return text
}

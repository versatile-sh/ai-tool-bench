package stats

import (
	"math"
	"slices"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

const (
	lessPerRight   = "less per right result"
	morePerRight   = "more per right result"
	noRightResult  = "no right result"
	halfConfidence = 0.975
)

// Spent is what one item used per run on both sides, and how many of its runs were right; nil is a missing measurement.
type Spent struct {
	Family               string
	Reference, Candidate *float64
	Checks               CountPair
}

type bill struct{ reference, candidate, referenceRight, candidateRight float64 }

func (b bill) plus(o bill, sign float64) bill {
	return bill{
		b.reference + sign*o.reference, b.candidate + sign*o.candidate,
		b.referenceRight + sign*o.referenceRight, b.candidateRight + sign*o.candidateRight,
	}
}

func (b bill) ratio() float64 {
	return math.Log(b.candidate / b.candidateRight * b.referenceRight / b.reference)
}

// PerRight divides everything that all runs of a side used by the number of its right results, so failed runs cost and give nothing.
func PerRight(items []Spent) result.PerRight {
	out := result.PerRight{Verdict: noData}
	families, all := bills(items, &out)
	out.Independent = len(families)
	if out.N == 0 {
		return out
	}
	out.Reference, out.Candidate = each(all.reference, all.referenceRight), each(all.candidate, all.candidateRight)
	if out.Reference == nil || out.Candidate == nil {
		out.Verdict = noRightResult
		return out
	}
	center := all.ratio()
	change := percent(math.Exp(center))
	out.ChangePct = &change
	if len(families) < FewestItems {
		out.Verdict = tooFew
		return out
	}
	out.Verdict = notProven
	without := make([]float64, len(families))
	for i, one := range families {
		rest := all.plus(one, -1)
		if rest.referenceRight == 0 || rest.candidateRight == 0 {
			return out
		}
		without[i] = rest.ratio()
	}
	low, high := aroundJackknife(center, without)
	low, high = percent(math.Exp(low)), percent(math.Exp(high))
	out.CI95Pct = &[2]float64{low, high}
	switch {
	case high < 0:
		out.Verdict = lessPerRight
	case low > 0:
		out.Verdict = morePerRight
	}
	return out
}

// Dearer says whether one right result is proven to take more on the side of the tool.
func Dearer(p result.PerRight) bool { return p.Verdict == morePerRight }

func bills(items []Spent, out *result.PerRight) (families []bill, all bill) {
	groups, alone := map[string]bill{}, []bill(nil)
	for _, item := range items {
		if !positive(item.Reference) || !positive(item.Candidate) || !counted(item.Checks.Reference) || !counted(item.Checks.Candidate) {
			out.Dropped++
			continue
		}
		out.N++
		before, after := item.Checks.Reference, item.Checks.Candidate
		one := bill{
			*item.Reference * float64(before.Total), *item.Candidate * float64(after.Total),
			float64(before.Passed), float64(after.Passed),
		}
		if item.Family == "" {
			alone = append(alone, one)
		} else {
			groups[item.Family] = groups[item.Family].plus(one, 1)
		}
	}
	for _, one := range groups {
		alone = append(alone, one)
	}
	slices.SortFunc(alone, func(a, b bill) int {
		return slices.Compare(
			[]float64{a.reference, a.candidate, a.referenceRight, a.candidateRight},
			[]float64{b.reference, b.candidate, b.referenceRight, b.candidateRight},
		)
	})
	for _, one := range alone {
		all = all.plus(one, 1)
	}
	return alone, all
}

func each(used, right float64) *float64 {
	if right == 0 {
		return nil
	}
	value := round(used/right, 4)
	return &value
}

func aroundJackknife(center float64, without []float64) (low, high float64) {
	middle, sum, n := mean(without), 0.0, float64(len(without))
	for _, v := range without {
		sum += float64((v - middle) * (v - middle))
	}
	reach := StudentT(halfConfidence, n-1) * math.Sqrt(sum*(n-1)/n)
	return center - reach, center + reach
}

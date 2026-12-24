package stats

import (
	"math"

	bench "github.com/versatile-sh/bench-engine/core/stats"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

// MarginPoints is the loss of quality that must be excluded: 10 points is one more failed job in ten, a loss a user
// would notice. 50 pairs of runs seldom exclude it; docs/INTERVALS.md says how often the larger recordings do.
const MarginPoints = 10

// CountPair is one item with the number of right results on both sides; nil is a missing measurement.
type CountPair struct{ Reference, Candidate *result.Count }

// Outcome compares how often each side did the job, over all runs, with Wilson and Newcombe intervals.
// Runs of one task resemble each other, so the true uncertainty is larger than the interval shows.
func Outcome(pairs []CountPair, marginPoints float64) result.Quality {
	out := result.Quality{MarginPoints: marginPoints, Verdict: result.QualityNotProven}
	var before, after result.Count
	for _, p := range pairs {
		if !counted(p.Reference) || !counted(p.Candidate) {
			continue
		}
		add(&before, *p.Reference)
		add(&after, *p.Candidate)
		switch change := p.Candidate.Passed*p.Reference.Total - p.Reference.Passed*p.Candidate.Total; {
		case change > 0:
			out.Better++
		case change < 0:
			out.Worse++
		default:
			out.Equal++
		}
	}
	out.Reference, out.Candidate = Sampled(before), Sampled(after)
	if before.Total == 0 {
		return out
	}
	p := round(SignTest(out.Better, out.Worse), 4)
	out.SignTestP = &p
	difference := percentage(after) - percentage(before)
	low, high := newcombe(before, after)
	low, high = round(low, 1), round(high, 1)
	out.DifferencePoints = round(difference, 1)
	out.CI95Points = &[2]float64{low, high}
	switch {
	case low > 0:
		out.Verdict = result.QualityBetter
	case high < 0:
		out.Verdict = result.QualityWorse
	case low > -marginPoints:
		out.Verdict = result.QualityHeld
	}
	return out
}

// Shown compares information that was counted completely; both is how much of it the two sides show alike.
// One piece that only the reference shows makes the quality worse, whatever the other side shows in exchange.
func Shown(reference, candidate result.Count, both int) result.Quality {
	out := result.Quality{
		Reference: pass(reference), Candidate: pass(candidate),
		Better: candidate.Passed - both, Worse: reference.Passed - both, Verdict: result.QualityHeld,
	}
	out.Equal = candidate.Total - out.Better - out.Worse
	out.DifferencePoints = pointsBetween(reference, candidate)
	switch {
	case candidate.Total == 0:
		out.Verdict = result.QualityNotProven
	case out.Worse > 0:
		out.Verdict = result.QualityWorse
	case out.Better > 0:
		out.Verdict = result.QualityBetter
	}
	return out
}

// WrongPair is one item with the number of wrong things that each side names; an item without a family is a family of its own.
type WrongPair struct {
	Family               string
	Reference, Candidate int
}

// Wrong compares the wrong things that two sides name; the items of one family are added up first, and none is a number like any other.
func Wrong(pairs []WrongPair) result.Wrong {
	var out result.Wrong
	var families []WrongPair
	at := map[string]int{}
	for _, p := range pairs {
		out.Reference += p.Reference
		out.Candidate += p.Candidate
		i, known := at[p.Family]
		if p.Family == "" || !known {
			at[p.Family], i = len(families), len(families)
			families = append(families, WrongPair{})
		}
		families[i].Reference += p.Reference
		families[i].Candidate += p.Candidate
	}
	for _, f := range families {
		switch {
		case f.Candidate < f.Reference:
			out.Fewer++
		case f.Candidate > f.Reference:
			out.More++
		default:
			out.Equal++
		}
	}
	out.SignTestP = round(SignTest(out.Fewer, out.More), 4)
	return out
}

func pointsBetween(reference, candidate result.Count) float64 {
	const smallest = 0.1
	if candidate.Passed == reference.Passed || candidate.Total == 0 {
		return 0
	}
	exact := 100 * float64(candidate.Passed-reference.Passed) / float64(candidate.Total)
	if math.Abs(exact) < smallest {
		return math.Copysign(smallest, exact)
	}
	return round(exact, 1)
}

// Complete is the score of one side when everything was counted, so it has no interval.
func Complete(c result.Count) result.Pass { return pass(c) }

// Sampled is the score of one side over a sample of runs: the percentage with its Wilson interval.
func Sampled(c result.Count) result.Pass {
	out := pass(c)
	if c.Total > 0 {
		ends := Wilson(c)
		out.CI95Pct = &ends
	}
	return out
}

// Wilson is the 95% interval of a success rate, in percent; without any run it is 0 to 100.
func Wilson(c result.Count) [2]float64 {
	low, high := wilson(c)
	return [2]float64{round(low, 1), round(high, 1)}
}

// State reads the deciding metric together with the first outcome.
// A saving counts as good only when quality held or got better.
func State(deciding result.Paired, outcomes result.Ordered[result.Quality]) string {
	switch deciding.Verdict {
	case noChange:
		return result.NoChange
	case worsens:
		return result.CostsMore
	case notProven:
		return result.SavingNotProven
	case improves:
		return savingState(outcomes)
	case tooFew:
		return result.TooFew
	default:
		return result.NoData
	}
}

// FirstCheck is the quality check that a state reads; a promise of the project and a check that is only shown are none.
func FirstCheck(outcomes result.Ordered[result.Quality]) *result.Quality {
	for i := range outcomes {
		if q := &outcomes[i].Value; !q.Candidate.Promise && q.Verdict != result.NotAsked {
			return q
		}
	}
	return nil
}

func savingState(outcomes result.Ordered[result.Quality]) string {
	first := FirstCheck(outcomes)
	if first == nil {
		return result.SavesQualityNotMeasured
	}
	switch first.Verdict {
	case result.QualityHeld, result.QualityBetter:
		return result.SavesQualityHeld
	case result.QualityWorse:
		return result.SavesQualityLost
	default:
		return result.SavesQualityNotProven
	}
}

func counted(c *result.Count) bool {
	return c != nil && c.Total > 0
}

func add(sum *result.Count, c result.Count) {
	sum.Passed += c.Passed
	sum.Total += c.Total
}

func percentage(c result.Count) float64 {
	return 100 * float64(c.Passed) / float64(c.Total)
}

func pass(c result.Count) result.Pass {
	if c.Total == 0 {
		return result.Pass{Count: c}
	}
	share := round(percentage(c), 1)
	if c.Passed < c.Total {
		share = min(share, 99.9)
	}
	return result.Pass{Count: c, Pct: share}
}

func wilson(c result.Count) (low, high float64) {
	low, high = bench.Wilson(c.Passed, c.Total, bench.Z95)
	return 100 * low, 100 * high
}

func newcombe(before, after result.Count) (low, high float64) {
	p, q := percentage(before), percentage(after)
	pLow, pHigh := wilson(before)
	qLow, qHigh := wilson(after)
	return q - p - math.Hypot(q-qLow, pHigh-p), q - p + math.Hypot(qHigh-q, p-pLow)
}

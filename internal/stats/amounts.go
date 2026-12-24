package stats

import (
	"maps"
	"math"
	"slices"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

// Used is what one job took once on each side with the same wording; nil is a missing value and zero is a real one.
type Used struct {
	Job, Family          string
	Reference, Candidate *float64
}

// CompareRuns compares an amount over runs in pairs. The sign test over the families decides, and the interval and
// the signed ranks can only take a proof away. When most jobs have none on both sides, there are only the totals.
func CompareRuns(runs []Used, better string, smallest float64, stress bool) result.Paired {
	values, total, checks, empty := byFamily(runs)
	out := result.Paired{N: total.jobs, Dropped: empty, Verdict: noData}
	if out.N == 0 {
		return out
	}
	out.Independent, out.Checks = len(values), checks
	out.Totals = &result.Totals{ReferenceTotal: round(total.reference, 4), CandidateTotal: round(total.candidate, 4)}
	if 2*total.withAny < total.jobs {
		out.Verdict, out.OnlyTotals, out.JobsWithAny = result.NoVerdict, result.MostlyNone, new(total.withAny)
		return out
	}
	unmoved := stillBalances(smallest)
	d, ranks := decide(values, unmoved, better, seed, resamples), SignedRank(unmoved.votes(values))
	checks.SignedRankP = new(round(ranks, 4))
	out.Effect = &result.Effect{
		TotalChangePct:  changeOf(balance(total.reference, total.candidate)),
		MedianChangePct: changeOf(Median(values)), GeomeanChangePct: changeOf(mean(values)),
		Better: d.wins, Worse: d.losses, Equal: len(values) - d.wins - d.losses, SignTestP: round(d.p, 4),
	}
	out.Verdict = d.verdict
	if len(values) < FewestItems {
		out.Verdict = tooFew
		return out
	}
	out.CI95Pct = &d.ends
	out.MostOnly = d.mostOnly()
	if stress {
		out.Stress = overturn(values, unmoved, better, d.verdict)
	}
	if (d.verdict == improves || d.verdict == worsens) && !below(ranks, significant) {
		checks.TookAway, out.Verdict = result.LostToRanks, notProven
	}
	return out
}

type sums struct {
	reference, candidate float64
	pairs, jobs, withAny int
}

func (s sums) plus(job sums) sums {
	each := float64(job.pairs)
	s.reference, s.candidate, s.pairs, s.jobs = s.reference+job.reference/each, s.candidate+job.candidate/each, s.pairs+job.pairs, s.jobs+1
	if job.reference+job.candidate > 0 {
		s.withAny++
	}
	return s
}

func byFamily(runs []Used) (values []float64, total sums, checks *result.RunChecks, empty int) {
	jobs, checks := map[[2]string]sums{}, &result.RunChecks{}
	for _, r := range runs {
		job := jobs[[2]string{r.Family, r.Job}]
		if amount(r.Reference) && amount(r.Candidate) {
			checks.Pairs++
			job.reference, job.candidate, job.pairs = job.reference+*r.Reference, job.candidate+*r.Candidate, job.pairs+1
		} else {
			checks.DroppedPairs++
		}
		jobs[[2]string{r.Family, r.Job}] = job
	}
	names := slices.SortedFunc(maps.Keys(jobs), func(a, b [2]string) int { return slices.Compare(a[:], b[:]) })
	var members []member
	for _, key := range names {
		job := jobs[key]
		if job.pairs == 0 {
			empty++
			continue
		}
		total = total.plus(job)
		members = append(members, member{key[0], balance(job.reference, job.candidate)})
	}
	_, values = joined(members)
	return values, total, checks, empty
}

func amount(v *float64) bool { return v != nil && *v >= 0 && !math.IsInf(*v, 0) }

func balance(reference, candidate float64) float64 {
	if reference+candidate == 0 {
		return 0
	}
	return (candidate - reference) / (candidate + reference)
}

// MostPct is the largest change in a recording; an end of a range that reaches it has no upper limit.
const MostPct = 199_800.0

func changeOf(balance float64) float64 {
	const most = 0.999
	balance = min(most, max(-1, balance))
	return percent((1 + balance) / (1 - balance))
}

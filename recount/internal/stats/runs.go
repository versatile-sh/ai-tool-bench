package stats

import (
	"math"
	"slices"
)

const normalPoint = 1.959963984540054

// Run is one pair of runs of one job; a value that is not there is nil.
type Run struct {
	Job, Family          string
	Reference, Candidate *float64
}

func (r Run) complete() bool { return r.Reference != nil && r.Candidate != nil }

type group struct {
	family               string
	reference, candidate float64
	runs                 float64
}

func byJob(runs []Run) (jobs []group, pairs, broken, empty int) {
	place := map[string]int{}
	var all []group
	for _, run := range runs {
		key := run.Family + "\n" + run.Job
		at, known := place[key]
		if !known {
			at = len(all)
			place[key] = at
			all = append(all, group{family: run.Family})
		}
		if !run.complete() || *run.Reference < 0 || *run.Candidate < 0 {
			broken++
			continue
		}
		pairs++
		all[at].runs++
		all[at].reference += *run.Reference
		all[at].candidate += *run.Candidate
	}
	for _, job := range all {
		if job.runs == 0 {
			empty++
			continue
		}
		jobs = append(jobs, job)
	}
	return jobs, pairs, broken, empty
}

func familyMeans(jobs []group, value func(group) float64) []float64 {
	var pairs []Pair
	for _, job := range jobs {
		pairs = append(pairs, Pair{Family: job.family})
	}
	var out []float64
	for _, members := range Families(pairs) {
		sum := 0.0
		for _, i := range members {
			sum += value(jobs[i])
		}
		out = append(out, sum/float64(len(members)))
	}
	return out
}

// RunSummary is the comparison of an amount over pairs of runs; WithAny counts the jobs where a side used any.
type RunSummary struct {
	Summary
	Pairs, Broken, Empty, WithAny int
	SignedRanks                   float64
}

// MostlyNone says that more than half of the jobs have zero on both sides, so that no typical change is given.
func (s RunSummary) MostlyNone() bool { return s.N-s.WithAny > s.WithAny }

// SummariseRuns joins the runs of a job, then the jobs of a family, on the scale from -1 to 1. A total adds the average run of each job.
// A family that changes by less than the smallest share counts as unchanged.
func SummariseRuns(runs []Run, smallest float64) RunSummary {
	jobs, pairs, broken, empty := byJob(runs)
	out := RunSummary{Pairs: pairs, Broken: broken, Empty: empty}
	out.N = len(jobs)
	for _, job := range jobs {
		out.ReferenceTotal += job.reference / job.runs
		out.CandidateTotal += job.candidate / job.runs
		out.WithAny += whole(job.reference > 0 || job.candidate > 0)
	}
	if out.N == 0 {
		return out
	}
	values := familyMeans(jobs, func(g group) float64 { return scale(g.reference, g.candidate) })
	out.Summary = out.Vote(values, Moved(values, smallest, FromScale))
	out.Edge = [2]float64{Place(-shownAsZero), Place(shownAsZero)}
	out.Total = FromScale(scale(out.ReferenceTotal, out.CandidateTotal))
	out.Median = FromScale(Median(values))
	out.Typical = FromScale(mean(values))
	out.SignedRanks = SignedRanks(out.Votes)
	return out
}

func scale(reference, candidate float64) float64 {
	if reference == 0 && candidate == 0 {
		return 0
	}
	return 1 - 2*reference/(reference+candidate)
}

// FromScale turns a place between -1 and 1 into a change in percent; 0.999 is the highest place.
func FromScale(place float64) float64 {
	place = math.Max(-1, math.Min(0.999, place))
	return 200 * place / (1 - place)
}

// Place is the place on the scale from -1 to 1 of a change in percent, the way back of FromScale.
func Place(percent float64) float64 { return percent / (200 + percent) }

// OnScale reads the ends of an interval of logarithms as places between -1 and 1.
func (i Interval) OnScale() Interval {
	turn := func(percent float64) float64 { return FromScale(math.Log1p(percent / 100)) }
	both := func(span [2]float64) [2]float64 { return [2]float64{turn(span[0]), turn(span[1])} }
	return Interval{Low: turn(i.Low), High: turn(i.High), LowSpan: both(i.LowSpan), HighSpan: both(i.HighSpan), Exact: i.Exact}
}

// SignedRanks counts every choice of signs for the ranks of the values that are not zero.
func SignedRanks(values []float64) float64 {
	var sizes []float64
	for _, value := range values {
		if math.Abs(value) > zero {
			sizes = append(sizes, value)
		}
	}
	ways := map[int]float64{0: 1}
	seen, whole := 0, 0
	for _, value := range sizes {
		smaller, same := 0, 0
		for _, other := range sizes {
			switch gap := math.Abs(other) - math.Abs(value); {
			case gap < -1e-12*math.Abs(value):
				smaller++
			case gap <= 1e-12*math.Abs(value):
				same++
			}
		}
		rank := 2*smaller + same + 1
		whole += rank
		if value > 0 {
			seen += rank
		}
		next := map[int]float64{}
		for sum, chance := range ways {
			next[sum] += chance / 2
			next[sum+rank] += chance / 2
		}
		ways = next
	}
	far, reached := math.Abs(float64(2*seen-whole)), 0.0
	for sum, chance := range ways {
		if math.Abs(float64(2*sum-whole)) >= far {
			reached += chance
		}
	}
	return math.Min(1, reached)
}

// Judgement is the comparison of right answers over pairs of runs; the ends are in points.
type Judgement struct {
	Pairs, Broken, Jobs, Families int
	OnlyReference, OnlyCandidate  int
	ReferenceRight                int
	CandidateRight                int
	Better, Worse, Equal          int
	Coin                          float64
	OverPairs                     [2]float64
	OverJobs, OverFamilies        [2]float64
	Deepest                       *Loss
}

// Loss is one group of jobs with its right answers on both sides.
type Loss struct {
	Name                string
	Before, After, Runs int
}

func deepestLoss(runs []Run) *Loss {
	var groups []Loss
	for _, run := range runs {
		if !run.complete() {
			continue
		}
		name := run.Family
		if name == "" {
			name = run.Job
		}
		at := slices.IndexFunc(groups, func(g Loss) bool { return g.Name == name })
		if at < 0 {
			at, groups = len(groups), append(groups, Loss{Name: name})
		}
		groups[at].Runs++
		groups[at].Before += whole(*run.Reference > 0)
		groups[at].After += whole(*run.Candidate > 0)
	}
	var deepest *Loss
	for i := range groups {
		one := &groups[i]
		if one.After >= one.Before {
			continue
		}
		if deepest == nil || one.deeper(*deepest) {
			deepest = one
		}
	}
	return deepest
}

func (l Loss) deeper(other Loss) bool {
	mine, its := float64(l.Before-l.After)/float64(l.Runs), float64(other.Before-other.After)/float64(other.Runs)
	switch {
	case math.Abs(mine-its) > zero:
		return mine > its
	case l.Runs != other.Runs:
		return l.Runs > other.Runs
	}
	return l.Name < other.Name
}

// Judge compares the runs; one is right and zero is wrong.
func Judge(runs []Run) Judgement {
	jobs, pairs, broken, _ := byJob(runs)
	out := Judgement{Pairs: pairs, Broken: broken, Jobs: len(jobs), Deepest: deepestLoss(runs)}
	for _, run := range runs {
		if !run.complete() {
			continue
		}
		before, after := *run.Reference > 0, *run.Candidate > 0
		out.ReferenceRight += whole(before)
		out.CandidateRight += whole(after)
		out.OnlyReference += whole(before && !after)
		out.OnlyCandidate += whole(after && !before)
	}
	if pairs == 0 {
		out.Coin = 1
		return out
	}
	change := func(g group) float64 { return (g.candidate - g.reference) / g.runs }
	var each []float64
	for _, job := range jobs {
		value := change(job)
		each = append(each, value)
		out.Better += whole(value > 0)
		out.Worse += whole(value < 0)
	}
	families := familyMeans(jobs, change)
	out.Equal, out.Families = len(jobs)-out.Better-out.Worse, len(families)
	out.Coin = SignTest(out.OnlyReference, out.OnlyCandidate)
	out.OverPairs = ScoreInterval(pairs, out.OnlyCandidate, out.OnlyReference)
	out.OverJobs, out.OverFamilies = studentInterval(each), studentInterval(families)
	return out
}

func whole(yes bool) int {
	if yes {
		return 1
	}
	return 0
}

func studentInterval(values []float64) [2]float64 {
	if len(values) < 2 {
		return [2]float64{-100, 100}
	}
	center, n := mean(values), float64(len(values))
	reach := StudentPoint(len(values)-1) * math.Sqrt(squares(values)/(n-1)/n)
	return [2]float64{math.Max(-100, 100*(center-reach)), math.Min(100, 100*(center+reach))}
}

// ScoreInterval is the interval of Tango for the difference of two shares of the same pairs, in points.
// The most likely share of losses under a difference is found where the likelihood stops rising.
func ScoreInterval(pairs, wins, losses int) [2]float64 {
	n, b, c := float64(pairs), float64(wins), float64(losses)
	far := func(difference float64) float64 {
		low, high := math.Max(0, -difference), (1-difference)/2
		for range 100 {
			q := (low + high) / 2
			if rising(b, q+difference)+rising(c, q)-2*rising(n-b-c, 1-2*q-difference) > 0 {
				low = q
			} else {
				high = q
			}
		}
		gap := b - c - n*difference
		return gap*gap - normalPoint*normalPoint*n*(2*low+difference-difference*difference)
	}
	seen := (b - c) / n
	edge := func(outside float64) float64 {
		inside := seen
		for range 60 {
			middle := (inside + outside) / 2
			if far(middle) < 0 || middle == seen {
				inside = middle
			} else {
				outside = middle
			}
		}
		return 100 * inside
	}
	return [2]float64{edge(-1), edge(1)}
}

func rising(count, share float64) float64 {
	if count == 0 {
		return 0
	}
	return count / math.Max(share, 1e-300)
}

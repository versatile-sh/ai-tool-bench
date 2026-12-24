package stats

import (
	"cmp"
	"maps"
	"slices"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

// JobsForAll is how many separate groups of jobs a sentence about jobs in general needs. If a tool always failed in
// one kind of ten, 35 kinds drawn at random would hold none of it in 2.5 of 100 recordings.
const JobsForAll = 35

// Judged is one job done once on each side with the same wording; Passed is nil when nobody could judge it.
// Jobs of one Family, such as one library, resemble each other; an empty Family means that the job stands alone.
type Judged struct {
	Job, Family          string
	Reference, Candidate *bool
}

// McNemar is the exact probability that a fair coin splits the pairs with one right side at least this unevenly.
func McNemar(onlyReference, onlyCandidate int) float64 { return SignTest(onlyCandidate, onlyReference) }

// OutcomeOfPairs compares how often each side was right over runs that were made in pairs.
// Its interval holds three: over the pairs, over the jobs and over the families, so likeness cannot make it too narrow.
func OutcomeOfPairs(runs []Judged, marginPoints float64) result.Quality {
	out := result.Quality{MarginPoints: marginPoints, Verdict: result.QualityNotProven, Pairs: &result.QualityPairs{}}
	var before, after result.Count
	jobs := newTree()
	for _, r := range runs {
		if r.Reference == nil || r.Candidate == nil {
			out.Pairs.Dropped++
			continue
		}
		before.Total++
		after.Total++
		change := 0.0
		if *r.Reference {
			before.Passed++
			change--
		}
		if *r.Candidate {
			after.Passed++
			change++
		}
		if change > 0 {
			out.Pairs.OnlyCandidate++
		} else if change < 0 {
			out.Pairs.OnlyReference++
		}
		jobs.add(r.Family, r.Job, change)
	}
	out.Reference, out.Candidate = Sampled(before), Sampled(after)
	p := out.Pairs
	p.Pairs, p.McNemarP = before.Total, 1
	if before.Total == 0 {
		return out
	}
	byJob, byFamily := jobs.means()
	out.Better, out.Worse, out.Equal = directions(byJob)
	p.Jobs, p.Independent = len(byJob), len(byFamily)
	p.McNemarP = round(McNemar(p.OnlyReference, p.OnlyCandidate), 4)
	low, high := tango(p.Pairs, p.OnlyCandidate, p.OnlyReference)
	p.OverPairs = [2]float64{round(low, 1), round(high, 1)}
	for _, level := range []struct {
		values []float64
		ends   **[2]float64
	}{{byJob, &p.OverJobs}, {byFamily, &p.OverFamilies}} {
		from, to := aroundMean(level.values)
		*level.ends = &[2]float64{round(from, 1), round(to, 1)}
		low, high = min(low, from), max(high, to)
	}
	low, high = round(low, 1), round(high, 1)
	out.DifferencePoints = pointsBetween(before, after)
	out.CI95Points = &[2]float64{low, high}
	p.General, p.LargestLoss = p.Independent >= JobsForAll, largestLoss(runs)
	luck := !below(McNemar(p.OnlyReference, p.OnlyCandidate), significant)
	switch {
	case low > 0 && !luck:
		out.Verdict = result.QualityBetter
	case high < 0 && !luck:
		out.Verdict = result.QualityWorse
	case low > -marginPoints && high >= 0:
		out.Verdict = result.QualityHeld
	}
	p.Alone = out.Verdict
	return out
}

func largestLoss(runs []Judged) *result.GroupLoss {
	groups := map[[2]string]*result.GroupLoss{}
	for _, r := range runs {
		if r.Reference == nil || r.Candidate == nil {
			continue
		}
		key := [2]string{r.Family}
		if r.Family == "" {
			key[1] = r.Job
		}
		if groups[key] == nil {
			groups[key] = &result.GroupLoss{Name: cmp.Or(key[0], key[1])}
		}
		g := groups[key]
		g.Reference.Total++
		g.Candidate.Total++
		if *r.Reference {
			g.Reference.Passed++
		}
		if *r.Candidate {
			g.Candidate.Passed++
		}
	}
	lost := func(g *result.GroupLoss) int { return g.Reference.Passed - g.Candidate.Passed }
	all := slices.SortedFunc(maps.Values(groups), func(a, b *result.GroupLoss) int {
		return cmp.Or(lost(b)*a.Reference.Total-lost(a)*b.Reference.Total, b.Reference.Total-a.Reference.Total, cmp.Compare(a.Name, b.Name))
	})
	if len(all) == 0 || lost(all[0]) <= 0 {
		return nil
	}
	return all[0]
}

func directions(values []float64) (up, down, same int) {
	for _, v := range values {
		switch {
		case v > 0:
			up++
		case v < 0:
			down++
		default:
			same++
		}
	}
	return up, down, same
}

func aroundMean(values []float64) (low, high float64) {
	const all = 100
	if len(values) < 2 {
		return -all, all
	}
	center, spread := meanAndError(values)
	reach := StudentT(halfConfidence, float64(len(values)-1)) * spread
	return max(-all, all*(center-reach)), min(all, all*(center+reach))
}

type jobSum struct {
	family     string
	sum, count float64
}

type tree struct{ jobs map[[2]string]*jobSum }

func newTree() tree { return tree{map[[2]string]*jobSum{}} }

func (t tree) add(family, job string, value float64) {
	key := [2]string{family, job}
	if t.jobs[key] == nil {
		t.jobs[key] = &jobSum{family: family}
	}
	t.jobs[key].sum += value
	t.jobs[key].count++
}

func (t tree) means() (byJob, byFamily []float64) {
	all := make([]member, 0, len(t.jobs))
	for _, job := range t.jobs {
		all = append(all, member{job.family, job.sum / job.count})
	}
	return joined(all)
}

type member struct {
	family string
	value  float64
}

func joined(members []member) (byJob, byFamily []float64) {
	families := map[string][]float64{}
	for _, m := range members {
		byJob = append(byJob, m.value)
		if m.family == "" {
			byFamily = append(byFamily, m.value)
		} else {
			families[m.family] = append(families[m.family], m.value)
		}
	}
	for _, values := range families {
		slices.Sort(values)
		byFamily = append(byFamily, settledZero(mean(values)))
	}
	slices.Sort(byJob)
	slices.Sort(byFamily)
	return byJob, byFamily
}

func settledZero(v float64) float64 {
	if v < 1e-12 && v > -1e-12 {
		return 0
	}
	return v
}

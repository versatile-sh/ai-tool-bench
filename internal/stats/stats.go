// Package stats compares two versions of the same items and says how sure the answer is.
package stats

import (
	"cmp"
	"math"
	"slices"
	"strconv"

	bench "github.com/versatile-sh/bench-engine/core/stats"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

const (
	significant = 0.05
	higher      = "higher"

	improves  = "improves"
	worsens   = "worsens"
	noChange  = "no change"
	notProven = "not proven"
	noData    = "no data"
	tooFew    = "too few to tell"
)

// FewestItems is the smallest number of independent items that can prove anything: with 5, even a perfect row
// of better items happens by luck in 6% of tests.
const FewestItems = 6

// Pair is one item measured on both sides; nil is a missing measurement.
// Items of one Family resemble each other and count as one independent value; an empty Family stands alone.
type Pair struct {
	Family               string
	Reference, Candidate *float64
}

type sample struct {
	family                    string
	reference, candidate, log float64
}

// Compare summarises a metric, dropping and counting pairs without two positive sides; better is lower or higher.
// An example that moves by a smaller share than smallest is unchanged. Limits meet the rounded numbers, and stress tries to overturn the verdict.
func Compare(pairs []Pair, better string, smallest float64, stress bool) result.Paired {
	usable := usableSamples(pairs)
	out := result.Paired{N: len(usable), Dropped: len(pairs) - len(usable), Verdict: noData}
	if len(usable) == 0 {
		return out
	}
	var before, after float64
	for _, s := range usable {
		before += s.reference
		after += s.candidate
	}
	logs := independent(usable)
	ratios := make([]float64, len(logs))
	for i, v := range logs {
		ratios[i] = math.Exp(v)
	}
	out.Independent = len(logs)
	unmoved := stillLogs(smallest)
	d := decide(logs, unmoved, better, seed, resamples)
	out.Verdict = d.verdict
	out.Totals = &result.Totals{ReferenceTotal: round(before, 4), CandidateTotal: round(after, 4)}
	out.Effect = &result.Effect{
		TotalChangePct:   percent(after / before),
		MedianChangePct:  percent(Median(ratios)),
		GeomeanChangePct: percent(math.Exp(mean(logs))),
		Better:           d.wins,
		Worse:            d.losses,
		Equal:            len(logs) - d.wins - d.losses,
		SignTestP:        round(d.p, 4),
	}
	if len(logs) < FewestItems {
		out.Verdict = tooFew
		return out
	}
	out.CI95Pct = &d.ends
	out.MostOnly = d.mostOnly()
	if stress {
		out.Stress = overturn(logs, unmoved, better, d.verdict)
	}
	return out
}

func usableSamples(pairs []Pair) []sample {
	usable := make([]sample, 0, len(pairs))
	for _, p := range pairs {
		if positive(p.Reference) && positive(p.Candidate) {
			usable = append(usable, sample{p.Family, *p.Reference, *p.Candidate, math.Log(*p.Candidate / *p.Reference)})
		}
	}
	slices.SortFunc(usable, func(a, b sample) int {
		return cmp.Or(cmp.Compare(a.log, b.log), cmp.Compare(a.reference, b.reference))
	})
	return usable
}

func independent(samples []sample) []float64 {
	var logs []float64
	families := map[string][]float64{}
	for _, s := range samples {
		if s.family == "" {
			logs = append(logs, s.log)
		} else {
			families[s.family] = append(families[s.family], s.log)
		}
	}
	for _, members := range families {
		middle := mean(members)
		if math.Abs(middle) < 1e-12 {
			middle = 0
		}
		logs = append(logs, middle)
	}
	slices.Sort(logs)
	return logs
}

func positive(v *float64) bool {
	return v != nil && *v > 0 && !math.IsInf(*v, 0)
}

type decision struct {
	verdict      string
	ends         [2]float64
	p            float64
	wins, losses int
}

func (d decision) mostOnly() bool {
	return below(d.p, significant) && d.ends[0] <= 0 && d.ends[1] >= 0
}

func below(p, limit float64) bool { return round(p, 4) < limit }

const sameChange = 1e-9

type still struct {
	low, high float64
	change    func(ratio float64) float64
}

func stillLogs(smallest float64) still {
	return still{math.Log1p(-smallest), math.Log1p(smallest), percent}
}

func stillBalances(smallest float64) still {
	return still{-smallest / (2 - smallest), smallest / (2 + smallest), func(ratio float64) float64 { return changeOf(math.Log(ratio)) }}
}

func (s still) votes(values []float64) []float64 {
	out := make([]float64, len(values))
	for i, v := range values {
		if v <= s.low+sameChange || v >= s.high-sameChange {
			out[i] = v
		}
	}
	return out
}

func decide(logs []float64, unmoved still, better string, seed uint64, resamples int) decision {
	more, less, _ := directions(unmoved.votes(logs))
	low, high := interval(logs, seed, resamples)
	d := decision{verdict: notProven, ends: [2]float64{unmoved.change(low), unmoved.change(high)}, wins: less, losses: more}
	helped, hurt := d.ends[1] < 0, d.ends[0] > 0
	if better == higher {
		d.wins, d.losses = more, less
		helped, hurt = hurt, helped
	}
	d.p = SignTest(d.wins, d.losses)
	switch {
	case d.wins == 0 && d.losses == 0:
		d.verdict = noChange
	case helped && below(d.p, significant) && d.wins > d.losses:
		d.verdict = improves
	case hurt && below(d.p, significant) && d.losses > d.wins:
		d.verdict = worsens
	}
	return d
}

func overturn(logs []float64, unmoved still, better, verdict string) *result.Stress {
	s := &result.Stress{Items: len(logs), Seeds: stressSeeds}
	for i := range logs {
		rest := slices.Concat(logs[:i], logs[i+1:])
		if len(rest) > 0 && decide(rest, unmoved, better, seed, stressResamples).verdict == verdict {
			s.SameWithoutOneItem++
		}
	}
	for other := range uint64(stressSeeds) {
		if decide(logs, unmoved, better, seed+1+other, stressResamples).verdict == verdict {
			s.SameWithOtherSeeds++
		}
	}
	p, exact := flipTest(logs)
	proven := verdict == improves || verdict == worsens
	s.FlipTestP, s.FlipTestExact = round(p, 4), exact
	s.FlipTestAgrees = proven == below(p, significant)
	s.Robust = s.SameWithoutOneItem == s.Items && s.SameWithOtherSeeds == s.Seeds && s.FlipTestAgrees
	return s
}

// Median returns the middle value, or NaN when there is none, so that a missing value never looks like zero.
func Median(values []float64) float64 {
	return bench.Median(values)
}

// Said picks the words for a proven verdict, and nothing for every other one.
func Said(verdict, good, bad string) string {
	switch verdict {
	case improves:
		return good
	case worsens:
		return bad
	default:
		return ""
	}
}

// Percentile returns the value that a share of the values (0 to 1) does not exceed, on a straight line between the two nearest.
// Share 0.5 is the median; no values give NaN.
func Percentile(values []float64, share float64) float64 {
	if len(values) == 0 {
		return math.NaN()
	}
	sorted := slices.Sorted(slices.Values(values))
	place := share * float64(len(sorted)-1)
	below := int(place)
	above := min(below+1, len(sorted)-1)
	return sorted[below] + (place-float64(below))*(sorted[above]-sorted[below])
}

func mean(values []float64) float64 {
	var sum float64
	for _, v := range values {
		sum += v
	}
	return sum / float64(len(values))
}

func percent(ratio float64) float64 {
	return round((ratio-1)*100, 1)
}

func round(v float64, decimals int) float64 {
	near, err := strconv.ParseFloat(strconv.FormatFloat(v, 'f', decimals, 64), 64)
	if err != nil || near == 0 {
		return 0
	}
	return near
}

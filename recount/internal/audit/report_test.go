package audit

import (
	"testing"

	"github.com/versatile-sh/ai-tool-bench/recount/internal/stats"
)

func TestANumberInTheMiddleOfTwoMayGoToEither(t *testing.T) {
	jobs := []stats.Run{}
	for name, sides := range map[string][2]float64{"a": {0, 0}, "b": {5, 6}, "c": {3, 3}} {
		jobs = append(jobs, stats.Run{Job: name, Reference: &sides[0], Candidate: &sides[1]})
	}
	middle := stats.SummariseRuns(jobs, 0.01).Typical
	for name, c := range map[string]struct {
		published any
		recounted float64
		right     bool
	}{
		"the even digit":            {6.2, middle, true},
		"the odd digit":             {6.3, middle, true},
		"two digits away":           {6.4, middle, false},
		"nothing is published":      {nil, middle, false},
		"a little above the middle": {6.2, 6.2501, false},
		"a little below the middle": {6.3, 6.2499, false},
		"a large sum in the middle": {812345.2, 812345.25 + 1e-10, true},
		"below zero":                {-6.2, -middle, true},
	} {
		r := newReport(name)
		r.rounded(node{value: c.published, path: name, seen: map[string]bool{}}, c.recounted, 1)
		if r.Checked != 1 || (len(r.Differences) == 0) != c.right {
			t.Errorf("%s: %v against %v gives %q", name, c.published, c.recounted, r.Differences)
		}
	}
}

func TestATotalAddsEveryJobThatAllSidesHave(t *testing.T) {
	pair := func(before, after *float64) map[string]*float64 {
		return map[string]*float64{"plain": before, "tool": after}
	}
	a := &auditor{arms: []armSpec{{Name: "plain"}, {Name: "tool"}}}
	for _, one := range []map[string]*float64{pair(new(0.0), new(0.303)), pair(new(2.0), new(1.0)), pair(new(4.0), nil), pair(new(1.0), new(0.0))} {
		a.items = append(a.items, item{values: map[string]map[string]*float64{"words": one}})
	}
	for run, want := range map[string]struct {
		jobs int
		used float64
	}{"run": {3, 1.303}, "": {1, 1}} {
		a.spec.Source.Run = run
		if values, used := a.measured("words", "tool"); len(values) != want.jobs || !sameValue(used, want.used) {
			t.Errorf("runs in %q: %v add up to %v, want %d jobs and %v", run, values, used, want.jobs, want.used)
		}
	}
}

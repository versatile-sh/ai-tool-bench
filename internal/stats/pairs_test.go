package stats

import (
	"errors"
	"fmt"
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

func judgedAs(job, family string, both, onlyReference, onlyCandidate, neither int) []Judged {
	var out []Judged
	for _, part := range []struct {
		times                int
		reference, candidate bool
	}{{both, true, true}, {onlyReference, true, false}, {onlyCandidate, false, true}, {neither, false, false}} {
		for range part.times {
			out = append(out, Judged{job, family, &part.reference, &part.candidate})
		}
	}
	return out
}

func TestTestsOfPairsMatchOtherPrograms(t *testing.T) {
	var data struct {
		McNemar []struct {
			OnlyReference int     `json:"only_reference"`
			OnlyCandidate int     `json:"only_candidate"`
			P             float64 `json:"p"`
		} `json:"mcnemar"`
		Tango []struct {
			Pairs, Wins, Losses int
			CI                  [2]float64
		} `json:"tango"`
		SignedRank []struct {
			Values []float64
			P      float64
			How    string
		} `json:"signed_rank"`
		MannWhitney []struct {
			First, Second []float64
			P, Share      float64
			How           string
		} `json:"mann_whitney"`
		AroundMean []struct {
			Values []float64
			CI     [2]float64
		} `json:"around_mean"`
	}
	readData(t, "pairs.json", &data)
	if len(data.McNemar) < 10 || len(data.Tango) < 16 || len(data.SignedRank) < 12 || len(data.MannWhitney) < 9 || len(data.AroundMean) < 4 {
		t.Fatal("the reference is not complete")
	}
	for _, c := range data.McNemar {
		if got := McNemar(c.OnlyReference, c.OnlyCandidate); !near(got, c.P, 1e-9) {
			t.Errorf("McNemar %d against %d: %v want %v", c.OnlyReference, c.OnlyCandidate, got, c.P)
		}
	}
	for _, c := range data.Tango {
		if low, high := tango(c.Pairs, c.Wins, c.Losses); !near(low, c.CI[0], 1e-5) || !near(high, c.CI[1], 1e-5) {
			t.Errorf("Tango %d, %d, %d: %v %v want %v", c.Pairs, c.Wins, c.Losses, low, high, c.CI)
		}
	}
	for _, c := range data.SignedRank {
		if got := SignedRank(c.Values); !near(got, c.P, 1e-9) {
			t.Errorf("signed ranks of %v (%s): %v want %v", c.Values, c.How, got, c.P)
		}
	}
	for _, c := range data.MannWhitney {
		got, err := MannWhitney(named("a", c.First), named("b", c.Second))
		if err != nil || !near(got.P, c.P, 1e-9) || !near(got.ShareAbove, c.Share, 1e-12) {
			t.Errorf("Mann-Whitney %d and %d (%s): %+v, %v want %v and %v", len(c.First), len(c.Second), c.How, got, err, c.P, c.Share)
		}
	}
	for _, c := range data.AroundMean {
		if low, high := aroundMean(c.Values); !near(low, c.CI[0], 1e-9) || !near(high, c.CI[1], 1e-9) {
			t.Errorf("around the mean of %d values: %v %v want %v", len(c.Values), low, high, c.CI)
		}
	}
}

func named(side string, values []float64) Group {
	g := Group{Values: values}
	for i := range values {
		g.Of = append(g.Of, fmt.Sprint(side, i))
	}
	return g
}

func TestMannWhitneyRefusesPairs(t *testing.T) {
	_, err := MannWhitney(Group{[]string{"fix-chi", "fix-toml"}, []float64{1, 2}}, Group{[]string{"build-chi", "fix-toml"}, []float64{3, 4}})
	if !errors.Is(err, ErrPaired) || !strings.Contains(err.Error(), "fix-toml") {
		t.Errorf("got %v", err)
	}
	for name, g := range map[string]Group{"empty": {}, "a missing name": {[]string{"a"}, []float64{1, 2}}} {
		if _, err := MannWhitney(named("x", []float64{1}), g); err == nil || errors.Is(err, ErrPaired) {
			t.Errorf("%s: got %v", name, err)
		}
	}
}

func TestSwappingTheSidesMirrorsEveryTestOfPairs(t *testing.T) {
	for _, c := range [][3]int{{50, 0, 3}, {54, 7, 2}, {6, 6, 0}} {
		low, high := tango(c[0], c[1], c[2])
		other, further := tango(c[0], c[2], c[1])
		if !near(low, -further, 1e-9) || !near(high, -other, 1e-9) || McNemar(c[1], c[2]) != McNemar(c[2], c[1]) {
			t.Errorf("%v: %v %v and %v %v", c, low, high, other, further)
		}
	}
	values, turned := []float64{3, -1, 2, 2, 0, -5, 7}, []float64{}
	for _, v := range values {
		turned = append(turned, -v)
	}
	if SignedRank(values) != SignedRank(turned) {
		t.Error("the signed ranks depend on the side")
	}
	a, b := named("a", []float64{1, 2, 2, 5}), named("b", []float64{2, 6, 7})
	one, err1 := MannWhitney(a, b)
	two, err2 := MannWhitney(b, a)
	if err1 != nil || err2 != nil || !near(one.P, two.P, 1e-12) || !near(one.ShareAbove, 1-two.ShareAbove, 1e-12) {
		t.Errorf("%+v %+v", one, two)
	}
}

func TestQualityOfPairs(t *testing.T) {
	spread := func(jobs, runs int, change func(job int) (onlyReference, onlyCandidate int)) []Judged {
		var all []Judged
		for j := range jobs {
			c, b := change(j)
			all = append(all, judgedAs(fmt.Sprint("job", j), "", runs-b-c, c, b, 0)...)
		}
		return all
	}
	none := func(int) (int, int) { return 0, 0 }
	var related []Judged
	for j := range 2 * JobsForAll {
		related = append(related, judgedAs(fmt.Sprint("job", j), fmt.Sprint("library", j%9), 1, 0, 0, 0)...)
	}
	for name, c := range map[string]struct {
		runs    []Judged
		margin  float64
		want    string
		general bool
	}{
		"no pair differs in 50":              {spread(10, 5, none), 10, result.QualityHeld, false},
		"no pair differs in too few":         {spread(6, 5, none), 10, result.QualityNotProven, false},
		"the same with a stricter margin":    {spread(10, 5, none), 5, result.QualityNotProven, false},
		"enough separate jobs":               {spread(50, 1, none), 10, result.QualityHeld, true},
		"enough jobs, but of nine libraries": {related, 10, result.QualityHeld, false},
		"one job always lost":                {spread(27, 5, func(j int) (int, int) { return 5 * b2i(j == 0), 0 }), 10, result.QualityNotProven, false},
		"every job loses a little":           {spread(27, 5, func(int) (int, int) { return 1, 0 }), 10, result.QualityWorse, false},
		"every job gains a little":           {spread(27, 5, func(int) (int, int) { return 0, 1 }), 10, result.QualityBetter, false},
		"one job explains the whole gain":    {spread(10, 10, func(j int) (int, int) { return 0, 5 * b2i(j == 0) }), 10, result.QualityHeld, false},
		"nothing measured":                   {nil, 10, result.QualityNotProven, false},
		"one job alone says nothing at all":  {spread(1, 200, none), 10, result.QualityNotProven, false},
	} {
		got := OutcomeOfPairs(c.runs, c.margin)
		if got.Verdict != c.want || got.Pairs.General != c.general || got.Pairs.Pairs != len(c.runs) {
			t.Errorf("%s: %+v, %+v", name, got, *got.Pairs)
		}
	}
}

func b2i(v bool) int {
	if v {
		return 1
	}
	return 0
}

func TestJobsOfOneLibraryDoNotCountAsSeparateProof(t *testing.T) {
	var alone, together []Judged
	for library := range 9 {
		for job := range 3 {
			lost := 0
			if library == 0 {
				lost = 2
			}
			name := fmt.Sprint(library, job)
			alone = append(alone, judgedAs(name, "", 5-lost, lost, 0, 0)...)
			together = append(together, judgedAs(name, fmt.Sprint(library), 5-lost, lost, 0, 0)...)
		}
	}
	a, b := OutcomeOfPairs(alone, MarginPoints), OutcomeOfPairs(together, MarginPoints)
	if a.Pairs.Independent != 27 || b.Pairs.Independent != 9 || b.Pairs.Jobs != 27 || a.Verdict != result.QualityHeld || b.Verdict != result.QualityNotProven {
		t.Errorf("alone %s %v, together %s %v", a.Verdict, *a.CI95Points, b.Verdict, *b.CI95Points)
	}
}

func TestTheGroupWithTheLargestLossIsNamedBesideHeld(t *testing.T) {
	yes, no := true, false
	pairs := func(family, job string, both, lost, won int) (runs []Judged) {
		for range both {
			runs = append(runs, Judged{job, family, &yes, &yes})
		}
		for range lost {
			runs = append(runs, Judged{job, family, &yes, &no})
		}
		for range won {
			runs = append(runs, Judged{job, family, &no, &yes})
		}
		return runs
	}
	thirteen := func(lost int) (runs []Judged) {
		for i := range 13 {
			name := string(rune('a' + i))
			if name == "c" {
				runs = append(runs, pairs(name, name+"-1", 10-lost, lost, 0)...)
				continue
			}
			runs = append(runs, pairs(name, name+"-1", 10, 0, 0)...)
		}
		return runs
	}
	got := OutcomeOfPairs(thirteen(4), MarginPoints)
	if want := (result.GroupLoss{Name: "c", Reference: result.Count{Passed: 10, Total: 10}, Candidate: result.Count{Passed: 6, Total: 10}}); got.Verdict != result.QualityHeld || got.Pairs.LargestLoss == nil || *got.Pairs.LargestLoss != want {
		t.Errorf("4 of 10 lost in one project: %s, %+v", got.Verdict, got.Pairs.LargestLoss)
	}
	left := Judged{"z-1", "z", &yes, nil}
	for name, c := range map[string]struct {
		runs []Judged
		want string
	}{
		"nothing is lost":                         {thirteen(0), ""},
		"a win hides no loss in another group":    {append(pairs("a", "a-1", 1, 0, 9), pairs("b", "b-1", 9, 1, 0)...), "b 10 9 10"},
		"a group whose wins make up for its loss": {pairs("a", "a-1", 1, 2, 2), ""},
		"the share counts and not the number":     {append(pairs("a", "a-1", 17, 3, 0), pairs("b", "b-1", 3, 2, 0)...), "b 5 3 5"},
		"two jobs of one group are added":         {slices.Concat(pairs("a", "a-1", 4, 1, 0), pairs("a", "a-2", 4, 1, 0), pairs("b", "b-1", 9, 1, 0)), "a 10 8 10"},
		"the same share: the larger group":        {append(pairs("a", "a-1", 4, 1, 0), pairs("b", "b-1", 8, 2, 0)...), "b 10 8 10"},
		"the same share and size: by name":        {append(pairs("b", "b-1", 4, 1, 0), pairs("a", "a-1", 4, 1, 0)...), "a 5 4 5"},
		"a pair without its partner is left out":  {append(pairs("a", "a-1", 4, 1, 0), left, left), "a 5 4 5"},
		"a job that stands alone is a group":      {append(pairs("", "x", 1, 1, 0), pairs("", "y", 1, 0, 0)...), "x 2 1 2"},
		"nobody could judge anything":             {[]Judged{left}, ""},
	} {
		shown, q := "", OutcomeOfPairs(c.runs, MarginPoints)
		if worst := q.Pairs.LargestLoss; worst != nil {
			shown = fmt.Sprint(worst.Name, " ", worst.Reference.Passed, " ", worst.Candidate.Passed, " ", worst.Candidate.Total)
		}
		if shown != c.want {
			t.Errorf("%s: got %q, want %q", name, shown, c.want)
		}
	}
}

func TestAMissingRunLeavesOutItsPartner(t *testing.T) {
	yes := true
	got := OutcomeOfPairs(append(judgedAs("a", "", 3, 1, 0, 1), Judged{"a", "", &yes, nil}, Judged{"a", "", nil, &yes}), MarginPoints)
	if got.Pairs.Dropped != 2 || got.Reference.Count != (result.Count{Passed: 4, Total: 5}) || got.Candidate.Passed != 3 || got.DifferencePoints != -20 {
		t.Errorf("%+v %+v", got, *got.Pairs)
	}
}

func amounts(jobs int, reference, candidate func(job, run int) float64, runs int, family func(job int) string) []Used {
	var out []Used
	for j := range jobs {
		for r := range runs {
			a, b := reference(j, r), candidate(j, r)
			out = append(out, Used{fmt.Sprint("job", j), family(j), &a, &b})
		}
	}
	return out
}

func TestAmountsOfRuns(t *testing.T) {
	single := func(int) string { return "" }
	hundred := func(int, int) float64 { return 100 }
	half := amounts(9, hundred, func(int, int) float64 { return 50 }, 5, single)
	got := CompareRuns(half, "lower", 0, true)
	if got.Verdict != improves || got.GeomeanChangePct != -50 || got.TotalChangePct != -50 || got.ReferenceTotal != 900 || got.CandidateTotal != 450 || got.Checks.Pairs != 45 || got.N != 9 || got.SignTestP != 0.0039 || *got.Checks.SignedRankP != 0.0039 || !got.Stress.Robust {
		t.Errorf("half: %+v %+v %+v", got, *got.Effect, *got.Checks)
	}
	if up := CompareRuns(half, "higher", 0, false); up.Verdict != worsens {
		t.Errorf("higher is better: %s", up.Verdict)
	}
	zeros := amounts(9, func(j, _ int) float64 { return float64((j + 1) % 2) }, func(int, int) float64 { return 0 }, 5, single)
	if got := CompareRuns(zeros, "lower", 0, false); got.Dropped != 0 || got.Equal != 4 || got.Better != 5 || got.Verdict != notProven || got.TotalChangePct != -100 {
		t.Errorf("zeros: %+v %+v", got, *got.Effect)
	}
	if got := CompareRuns(amounts(27, hundred, func(int, int) float64 { return 50 }, 5, func(j int) string { return fmt.Sprint(j / 6) }), "lower", 0, false); got.Independent != 5 || got.Verdict != tooFew || got.CI95Pct != nil {
		t.Errorf("five libraries: %+v", got)
	}
	bad, good := math.NaN(), 5.0
	gaps := append(slices.Clone(half), Used{"job0", "", nil, &good}, Used{"job0", "", &good, &bad}, Used{"other", "", nil, nil})
	if got := CompareRuns(gaps, "lower", 0, false); got.Dropped != 1 || got.Checks.DroppedPairs != 3 || got.GeomeanChangePct != -50 {
		t.Errorf("gaps: %+v %+v", got, *got.Checks)
	}
	if got := CompareRuns(nil, "lower", 0, true); got.Verdict != noData || got.Effect != nil {
		t.Errorf("nothing: %+v", got)
	}
}

func TestAMeasureThatMostJobsDoNotHaveKeepsOnlyItsTotals(t *testing.T) {
	some := func(jobs, withAny int) []Used {
		return amounts(jobs, func(j, _ int) float64 { return float64(min(1, max(0, withAny-j))) }, func(j, run int) float64 { return float64(min(1, max(0, withAny-j)) * run) }, 5, func(int) string { return "" })
	}
	for _, c := range []struct {
		jobs, withAny int
		only          bool
	}{{13, 6, true}, {13, 7, false}, {12, 6, false}, {12, 5, true}, {9, 0, true}, {1, 0, true}, {1, 1, false}} {
		runs := some(c.jobs, c.withAny)
		for _, better := range []string{"lower", "higher"} {
			got := CompareRuns(runs, better, 0.01, true)
			if (got.OnlyTotals != "") != c.only || got.N != c.jobs || got.ReferenceTotal != float64(c.withAny) || got.CandidateTotal != float64(2*c.withAny) || got.Checks.Pairs != 5*c.jobs {
				t.Errorf("%d of %d jobs have any: %+v %+v", c.withAny, c.jobs, got, *got.Totals)
			}
			if c.only && (got.Effect != nil || got.Stress != nil || got.Verdict != result.NoVerdict || *got.JobsWithAny != c.withAny || got.MostOnly || got.Checks.SignedRankP != nil) {
				t.Errorf("%d of %d jobs have any, and there is more than the totals: %+v", c.withAny, c.jobs, got)
			}
			if !c.only && (got.Effect == nil || got.Verdict == result.NoVerdict || got.JobsWithAny != nil || got.Checks.SignedRankP == nil) {
				t.Errorf("%d of %d jobs have any, and the change is missing: %+v", c.withAny, c.jobs, got)
			}
		}
	}
	swapped := some(13, 6)
	for i := range swapped {
		swapped[i].Reference, swapped[i].Candidate = swapped[i].Candidate, swapped[i].Reference
	}
	if one, other := CompareRuns(some(13, 6), "lower", 0, false), CompareRuns(swapped, "lower", 0, false); other.OnlyTotals != one.OnlyTotals || *other.JobsWithAny != *one.JobsWithAny || other.ReferenceTotal != one.CandidateTotal {
		t.Errorf("which side is which decides nothing: %+v and %+v", one, other)
	}
	unknown := append(some(5, 3), Used{"other", "", nil, nil}, Used{"another", "", nil, nil})
	if got := CompareRuns(unknown, "lower", 0, false); got.OnlyTotals != "" || got.N != 5 || got.Dropped != 2 {
		t.Errorf("a job without a number is no job that has none: %+v", got)
	}
}

func TestAnExampleThatHardlyMovesDidNotChange(t *testing.T) {
	before, after := 1000.0, []float64{990, 990.1, 1000, 1009.9, 1010, 980, 980, 980, 980}
	var texts []Pair
	for i := range after {
		texts = append(texts, Pair{"", &before, &after[i]})
	}
	runs := amounts(9, func(int, int) float64 { return 1000 }, func(j, _ int) float64 { return after[j] }, 3, func(int) string { return "" })
	for name, compare := range map[string]func(better string, smallest float64) result.Paired{
		"texts": func(better string, smallest float64) result.Paired { return Compare(texts, better, smallest, true) },
		"runs":  func(better string, smallest float64) result.Paired { return CompareRuns(runs, better, smallest, true) },
	} {
		every, enough, upward := compare("lower", 0), compare("lower", 0.01), compare("higher", 0.01)
		if every.Better != 6 || every.Worse != 2 || every.Equal != 1 {
			t.Errorf("%s: without a limit got %d better, %d worse and %d equal", name, every.Better, every.Worse, every.Equal)
		}
		if enough.Better != 5 || enough.Worse != 1 || enough.Equal != 3 || upward.Better != 1 || upward.Worse != 5 || upward.Equal != 3 {
			t.Errorf("%s: 1 percent up or down is a change and less is none: got %+v and %+v", name, *enough.Effect, *upward.Effect)
		}
		if *every.CI95Pct != *enough.CI95Pct || every.GeomeanChangePct != enough.GeomeanChangePct || every.MedianChangePct != enough.MedianChangePct || every.TotalChangePct != enough.TotalChangePct {
			t.Errorf("%s: the average keeps every change: %+v and %+v", name, *every.Effect, *enough.Effect)
		}
	}
	tiny := amounts(9, func(int, int) float64 { return 1000 }, func(int, int) float64 { return 995 }, 3, func(int) string { return "" })
	if got := CompareRuns(tiny, "lower", 0.01, true); got.Verdict != noChange || got.Equal != 9 || got.GeomeanChangePct != -0.5 || *got.Checks.SignedRankP != 1 {
		t.Errorf("half a percent in every example is no change: %+v %+v", got, *got.Effect)
	}
}

func TestMostExamplesMayImproveWhileTheAverageDoesNot(t *testing.T) {
	small, large := math.Log(0.9), math.Log(4)
	sixteen := func(rest float64) (texts []Pair, runs []Used) {
		for i := range 16 {
			change := small
			if i >= 13 {
				change = rest
			}
			before, after := 100.0, 100*math.Exp(change)
			texts = append(texts, Pair{"", &before, &after})
			runs = append(runs, Used{fmt.Sprint(i), "", &before, &after})
		}
		return texts, runs
	}
	for _, c := range []struct {
		rest    float64
		verdict string
		only    bool
	}{{large, notProven, true}, {-small / 4, improves, false}} {
		texts, runs := sixteen(c.rest)
		for name, got := range map[string]result.Paired{"texts": Compare(texts, "lower", 0.01, false), "runs": CompareRuns(runs, "lower", 0.01, false)} {
			if got.SignTestP != 0.0213 || got.Verdict != c.verdict || got.MostOnly != c.only || got.CI95Pct[1] > 0 != c.only {
				t.Errorf("%s, the others change by %.2f: %+v %+v", name, c.rest, got, *got.Effect)
			}
		}
	}
	texts, _ := sixteen(large)
	if got := Compare(texts[2:], "lower", 0.01, false); got.MostOnly || got.Verdict != notProven {
		t.Errorf("11 of 14 may be luck, and then nothing is said about most examples: %+v %+v", got, *got.Effect)
	}
}

func TestEveryWordAboutQualityFollowsFromTheNumbersShown(t *testing.T) {
	word := func(low, high float64, luck, pairs bool) string {
		switch {
		case low > 0 && !luck:
			return result.QualityBetter
		case high < 0 && !luck:
			return result.QualityWorse
		case low > -10 && (high >= 0 || !pairs):
			return result.QualityHeld
		}
		return result.QualityNotProven
	}
	near := [2]int{}
	for n := 40; n <= 120; n += 40 {
		for a := range n + 1 {
			for b := range n + 1 {
				before, after := result.Count{Passed: a, Total: n}, result.Count{Passed: b, Total: n}
				got := Outcome([]CountPair{{Reference: &before, Candidate: &after}}, 10)
				if want := word(got.CI95Points[0], got.CI95Points[1], false, false); got.Verdict != want {
					t.Fatalf("%d and %d of %d: %v is shown as %q, not %q", a, b, n, *got.CI95Points, got.Verdict, want)
				}
				if low, high := newcombe(before, after); word(low, high, false, false) != got.Verdict {
					near[0]++
				}
			}
		}
	}
	yes, no := true, false
	for n := 40; n <= 120; n += 4 {
		for lost := range 13 {
			for won := range 13 {
				low, high := tango(n, won, lost)
				if min(math.Abs(low), math.Abs(low+10), math.Abs(high)) > 0.1 {
					continue
				}
				var runs []Judged
				for i := range n {
					run := Judged{Job: fmt.Sprint(i), Family: fmt.Sprint(i), Reference: &yes, Candidate: &yes}
					if i < lost {
						run.Candidate = &no
					} else if i < lost+won {
						run.Reference = &no
					}
					runs = append(runs, run)
				}
				got := OutcomeOfPairs(runs, 10)
				luck := got.Pairs.McNemarP >= significant
				if want := word(got.CI95Points[0], got.CI95Points[1], luck, true); got.Verdict != want {
					t.Fatalf("%d lost and %d won of %d: %v is shown as %q, not %q", lost, won, n, *got.CI95Points, got.Verdict, want)
				}
				if word(min(low, got.Pairs.OverJobs[0]), max(high, got.Pairs.OverJobs[1]), luck, true) != got.Verdict {
					near[1]++
				}
			}
		}
	}
	if t.Logf("rounding decides the word %v times", near); near[0] < 5 || near[1] < 5 {
		t.Error("too few examples lie that near to a limit")
	}
}

func TestTheOrderOfTheRunsChangesNothing(t *testing.T) {
	runs := amounts(27, func(j, r int) float64 { return float64(100 + 7*j + r) }, func(j, r int) float64 { return float64(60 + 9*j%50 + 3*r) }, 5, func(j int) string { return fmt.Sprint(j / 3) })
	one := CompareRuns(runs, "lower", 0, true)
	slices.Reverse(runs)
	two := CompareRuns(runs, "lower", 0, true)
	if !reflect.DeepEqual(one, two) {
		t.Errorf("%+v %+v against %+v %+v", *one.Effect, *one.Checks, *two.Effect, *two.Checks)
	}
}

func TestTheSignedRanksOnlyTakeAProofAway(t *testing.T) {
	balances := []float64{0.074, -0.118, -0.052, -0.053, -0.067, -0.148, -0.135, -0.054, -0.069}
	runs := amounts(9, func(j, _ int) float64 { return 1 - balances[j] }, func(j, _ int) float64 { return 1 + balances[j] }, 1, func(int) string { return "" })
	got := CompareRuns(runs, "lower", 0, false)
	if alone := decide(slices.Clone(balances), stillBalances(0), "lower", seed, resamples); alone.p >= significant {
		t.Fatalf("the coin does not prove this example: %+v", alone)
	}
	if got.CI95Pct[1] >= 0 || *got.Checks.SignedRankP != 0.0547 || got.Checks.TookAway != result.LostToRanks || got.Verdict != notProven {
		t.Errorf("got %+v %+v %+v", got, *got.Effect, *got.Checks)
	}
}

func recorded(verdict string, better, worse int) result.Paired {
	p := measuredAs(verdict, better, worse)
	p.Checks = &result.RunChecks{}
	return p
}

func quality(verdict string, onlyReference, onlyCandidate int) result.Quality {
	return result.Quality{Verdict: verdict, Pairs: &result.QualityPairs{OnlyReference: onlyReference, OnlyCandidate: onlyCandidate, Alone: verdict}}
}

func TestTheTenMeasuresOfARecording(t *testing.T) {
	build := func(firstPart bool, q result.Quality) result.Result {
		r := result.Result{FirstPart: firstPart}
		for i := range 4 {
			c := result.Comparison{Main: i < 3, Metrics: result.Ordered[result.Paired]{{Key: "cost in dollars", Value: recorded(improves, 9, 0)}}}
			for m := range 8 {
				c.Metrics.Set(fmt.Sprint("measure ", m), recorded(improves, 9, 0))
			}
			c.Metrics.Set("noisy", recorded(worsens, 1, 8))
			c.Outcomes.Set("right", q)
			r.Comparisons = append(r.Comparisons, c)
		}
		Settle(&r)
		Settle(&r)
		return r
	}
	whole := build(false, quality(result.QualityHeld, 1, 1))
	main, other := whole.Comparisons[0], whole.Comparisons[3]
	if main.State != result.SavesQualityHeld || main.Metrics[0].Value.Settled.Questions != 3 || main.Metrics[1].Value.Verdict != improves {
		t.Errorf("the whole recording: %s %+v", main.State, *main.Metrics[0].Value.Settled)
	}
	if s := main.Metrics[1].Value.Settled; s.Questions != 10 || !s.Second || !near(s.CorrectedP, 10*SignTest(9, 0), 5e-5) {
		t.Errorf("the other measures: %+v", *s)
	}
	if noisy := main.Metrics[9].Value; noisy.Verdict != notProven || noisy.Settled.LostTo != result.LostToQuestions {
		t.Errorf("eight of nine: %+v", *noisy.Settled)
	}
	if other.State != result.SavesQualityHeld {
		t.Errorf("a second question: %s", other.State)
	}
	if lost := build(true, quality(result.QualityWorse, 20, 0)); lost.Comparisons[0].State != result.SavesQualityLost {
		t.Errorf("a clear loss of quality is hidden in the first part: %s", lost.Comparisons[0].State)
	}
	first := build(true, quality(result.QualityHeld, 0, 0))
	main, other = first.Comparisons[0], first.Comparisons[3]
	if main.State != result.SavesQualityNotProven || main.Outcomes[0].Value.Pairs.LostTo != result.LostToFirstPart {
		t.Errorf("the first part: %s %+v", main.State, *main.Outcomes[0].Value.Pairs)
	}
	if main.Metrics[1].Value.Verdict != notProven || other.Metrics[0].Value.Verdict != notProven || other.State != result.SavingNotProven {
		t.Errorf("the first part claims more than its main question: %s, %s", main.Metrics[1].Value.Verdict, other.State)
	}
}

func TestAMainSavingOfARecordingUsesHalfTheLimit(t *testing.T) {
	for _, c := range []struct {
		paired bool
		want   string
	}{{false, improves}, {true, notProven}} {
		value := recorded(improves, 8, 1)
		if !c.paired {
			value.Checks = nil
		}
		r := result.Result{Comparisons: []result.Comparison{{Metrics: metrics("cost", value)}}}
		Settle(&r)
		if got := r.Comparisons[0].Metrics[0].Value; got.Verdict != c.want {
			t.Errorf("in pairs %v: %s with %v", c.paired, got.Verdict, got.Settled.CorrectedP)
		}
	}
}

func TestALossNamesTheLimitThatItMissed(t *testing.T) {
	for _, c := range []struct {
		better, worse, questions int
		verdict, lostTo          string
	}{
		{10, 2, 1, notProven, result.LostToLook},
		{10, 2, 3, notProven, result.LostToLook},
		{9, 1, 1, improves, ""},
		{9, 1, 3, notProven, result.LostToQuestions},
	} {
		r := result.Result{Comparisons: []result.Comparison{{Metrics: metrics("cost", recorded(improves, c.better, c.worse))}}}
		for range c.questions - 1 {
			r.Comparisons = append(r.Comparisons, result.Comparison{Metrics: metrics("cost", recorded(notProven, 5, 4))})
		}
		Settle(&r)
		if got := r.Comparisons[0].Metrics[0].Value; got.Verdict != c.verdict || got.Settled.LostTo != c.lostTo {
			t.Errorf("%d against %d among %d: %s, %+v", c.better, c.worse, c.questions, got.Verdict, *got.Settled)
		}
	}
	for lost, want := range map[int]string{6: result.LostToLook, 7: result.LostToQuestions, 12: ""} {
		one := result.Comparison{Metrics: metrics("cost", recorded(improves, 9, 0), recorded(notProven, 5, 4))}
		one.Metrics.Set("calls", recorded(notProven, 5, 4))
		one.Outcomes.Set("right", quality(result.QualityWorse, lost, 0))
		r := result.Result{Comparisons: []result.Comparison{one}}
		Settle(&r)
		if got := r.Comparisons[0].Outcomes[0].Value.Pairs; got.LostTo != want {
			t.Errorf("%d answers lost: %+v, want %q", lost, *got, want)
		}
	}
}

func TestQualityHasToSurviveTheOtherQuestions(t *testing.T) {
	for _, c := range []struct {
		alone            string
		reference, other int
		want             string
	}{
		{result.QualityBetter, 0, 6, result.QualityHeld},
		{result.QualityWorse, 6, 0, result.QualityNotProven},
		{result.QualityBetter, 0, 12, result.QualityBetter},
		{result.QualityWorse, 12, 0, result.QualityWorse},
		{result.QualityHeld, 3, 3, result.QualityHeld},
	} {
		one := result.Comparison{Metrics: metrics("cost", recorded(improves, 9, 0))}
		for m := range 9 {
			one.Metrics.Set(fmt.Sprint(m), recorded(notProven, 5, 4))
		}
		one.Outcomes.Set("right", quality(c.alone, c.reference, c.other))
		r := result.Result{Comparisons: []result.Comparison{one}}
		Settle(&r)
		if got := r.Comparisons[0].Outcomes[0].Value; got.Verdict != c.want || got.Pairs.Questions != 10 {
			t.Errorf("%s, %d against %d: %s, %+v", c.alone, c.reference, c.other, got.Verdict, *got.Pairs)
		}
	}
}

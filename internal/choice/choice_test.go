package choice

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
	"github.com/versatile-sh/ai-tool-bench/internal/stats"
)

const hash = "020468de7539ce70ef1bceaf7cde2e8c4f2ca6c3afb84642aabc5c97d9fc2a0d"

var tool = &result.Tool{Name: "alpha", Version: "1.0", Input: "alpha"}

func arms() []result.Arm {
	return []result.Arm{{Name: "raw", Role: "baseline"}, {Name: "simple", Role: control}, {Name: "alpha", Role: "candidate", Tool: tool}}
}

func inputs() result.Ordered[result.Input] {
	return result.Ordered[result.Input]{{Key: "alpha", Value: result.Input{SHA256: hash}}}
}

func size(families int, before, after float64) result.Paired {
	pairs := make([]stats.Pair, families)
	for i := range pairs {
		reference, candidate := before*float64(i+10), after*float64(i+10)+float64(i%3)
		pairs[i] = stats.Pair{Reference: &reference, Candidate: &candidate}
	}
	return stats.Compare(pairs, "", 0, true)
}

func lost(verdict string) result.Ordered[result.Quality] {
	return result.Ordered[result.Quality]{{Key: "information", Value: result.Quality{Verdict: verdict}}}
}

func pair(arm, against string, families int, before, after float64, quality string) result.Comparison {
	return result.Comparison{Arm: arm, Against: against, Outcomes: lost(quality), Metrics: result.Ordered[result.Paired]{{Key: "tokens", Value: size(families, before, after)}}}
}

func piece(id, function, prefix string, families int) result.Result {
	r := result.Result{ID: id, Function: function, Arms: arms(), Inputs: inputs(), Comparisons: []result.Comparison{
		pair("alpha", "raw", families, 100, 50, result.QualityHeld),
		pair("simple", "raw", families, 100, 90, result.QualityHeld),
		pair("alpha", "simple", families, 90, 50, result.QualityHeld),
	}}
	for i := range families {
		r.Items = append(r.Items, result.Item{ID: fmt.Sprintf("%s%d", prefix, i)})
	}
	stats.Settle(&r)
	return r
}

func jobs(cost, time, quality string) result.Result {
	some := &[2]float64{-5, 5}
	c := result.Comparison{Arm: "alpha", Against: "raw", Outcomes: lost(quality), PerRightResult: result.Ordered[result.PerRight]{
		{Key: "cost", Value: result.PerRight{Verdict: cost, CI95Pct: some}}, {Key: "time", Value: result.PerRight{Verdict: time, CI95Pct: some}},
	}}
	return result.Result{ID: "jobs", Arms: arms(), Inputs: inputs(), Comparisons: []result.Comparison{c}, Harness: result.Harness{Board: result.WholeJobs, Model: "claude-sonnet-5-6"}}
}

func pasted(cost string, firstPart bool) func(*result.Result) {
	return func(r *result.Result) {
		r.FirstPart = firstPart
		r.Harness.Board = "Work from a shorter text"
		c := &r.Comparisons[0]
		c.PerRightResult = nil
		for _, name := range []string{dollars, wholeTime} {
			c.Metrics.Set(name, result.Paired{Verdict: cost, Effect: &result.Effect{CI95Pct: &[2]float64{-5, 5}}})
		}
	}
}

func only(t *testing.T, results ...result.Result) result.Choice {
	t.Helper()
	best, err := Make(results)
	if err != nil {
		t.Fatal(err)
	}
	return first(best)
}

func first(best result.Best) result.Choice {
	return best.Choices[slices.IndexFunc(best.Choices, func(c result.Choice) bool { return c.Function != "" })]
}

func TestOnNeedsAProvenFunctionAndWholeJobsWithoutALoss(t *testing.T) {
	const same = "not proven"
	good := jobs(same, same, result.QualityHeld)
	change := func(edit func(*result.Result)) []result.Result {
		r := piece("one", "read", "a", 12)
		edit(&r)
		stats.Settle(&r)
		return []result.Result{r, good}
	}
	without := func(edit func(*result.Result)) []result.Result {
		r := jobs(same, same, result.QualityHeld)
		edit(&r)
		return []result.Result{piece("one", "read", "a", 12), r}
	}
	for name, one := range map[string]struct {
		results []result.Result
		reason  string
	}{
		"proven":                      {change(func(*result.Result) {}), result.Proven},
		"no whole jobs":               {[]result.Result{piece("one", "read", "a", 12)}, result.Candidate},
		"whole jobs of another model": {without(func(r *result.Result) { r.Harness.Model = "another-model" }), result.Candidate},
		"whole jobs of another version": {without(func(r *result.Result) {
			r.Arms = slices.Clone(r.Arms)
			r.Arms[2].Tool = &result.Tool{Name: "alpha", Version: "0.9"}
		}), result.Candidate},
		"whole jobs that never used it":  {without(func(r *result.Result) { r.Arms = slices.Clone(r.Arms); r.Arms[2].ToolRuns = &result.ToolRuns{Of: 9} }), result.Candidate},
		"whole jobs without a price":     {without(func(r *result.Result) { r.Comparisons[0].PerRightResult = r.Comparisons[0].PerRightResult[1:] }), result.Candidate},
		"whole jobs too few to tell":     {without(func(r *result.Result) { r.Comparisons[0].PerRightResult[0].Value.CI95Pct = nil }), result.Candidate},
		"whole jobs without a check":     {without(func(r *result.Result) { r.Comparisons[0].Outcomes = nil }), result.Candidate},
		"jobs with a pasted text":        {without(pasted("not proven", false)), result.Proven},
		"the first part of a recording":  {without(pasted("not proven", true)), result.Candidate},
		"dearer jobs with a pasted text": {without(pasted("worsens", true)), result.LosesJobs},
		"dearer jobs":                    {[]result.Result{piece("one", "read", "a", 12), jobs("more per right result", same, result.QualityHeld)}, result.LosesJobs},
		"slower jobs":                    {[]result.Result{piece("one", "read", "a", 12), jobs(same, "more per right result", result.QualityHeld)}, result.LosesJobs},
		"worse jobs":                     {[]result.Result{piece("one", "read", "a", 12), jobs(same, same, result.QualityWorse)}, result.LosesJobs},
		"something lost":                 {change(func(r *result.Result) { r.Comparisons[0].Outcomes = lost(result.QualityWorse) }), result.NoQuality},
		"nobody checked":                 {change(func(r *result.Result) { r.Comparisons[0].Outcomes = nil }), result.NoQuality},
		"a second check fails": {change(func(r *result.Result) {
			r.Comparisons[0].Outcomes = append(lost(result.QualityHeld), result.Entry[result.Quality]{Key: "exit", Value: result.Quality{Verdict: result.QualityWorse}})
		}), result.NoQuality},
		"longer output":                      {change(func(r *result.Result) { r.Comparisons[0] = pair("alpha", "raw", 12, 50, 100, result.QualityHeld) }), result.NoSaving},
		"too few":                            {[]result.Result{piece("one", "read", "a", 5), good}, result.FewExamples},
		"the simple way":                     {change(func(r *result.Result) { r.Comparisons[2] = pair("alpha", "simple", 12, 50, 50, result.QualityHeld) }), result.SimplerWay},
		"never compared with the simple way": {change(func(r *result.Result) { r.Comparisons = r.Comparisons[:2] }), result.SimplerWay},
		"a simple way that loses something": {change(func(r *result.Result) {
			r.Comparisons = r.Comparisons[:2]
			r.Comparisons[1].Outcomes = lost(result.QualityWorse)
		}), result.Proven},
		"fragile": {change(func(r *result.Result) { r.Comparisons[0].Metrics[0].Value.Stress.Robust = false }), result.Fragile},
	} {
		got := only(t, one.results...)
		if !slices.Contains(result.Reasons(), got.Reason) || got.Reason != one.reason || (got.State == result.On) != (one.reason == result.Proven) || !strings.HasSuffix(got.Why, ".") {
			t.Errorf("%s: got %s, %s: %s", name, got.State, got.Reason, got.Why)
		}
	}
}

func TestManyFunctionsAtOnceAreCorrectedTogether(t *testing.T) {
	many := []result.Result{jobs("not proven", "not proven", result.QualityHeld)}
	for i := range 30 {
		many = append(many, piece(fmt.Sprintf("test-%d", i), fmt.Sprintf("function %d", i), fmt.Sprintf("f%d-", i), 9))
	}
	alone, err := Make(many[:2])
	if err != nil || first(alone).State != result.On || alone.Questions != 1 {
		t.Fatalf("got %+v, %v", alone, err)
	}
	all, err := Make(many)
	if err != nil {
		t.Fatal(err)
	}
	if one := first(all); all.Questions != 30 || one.Reason != result.ByLuck || *one.CorrectedP <= *first(alone).CorrectedP {
		t.Errorf("got %d questions and %+v", all.Questions, one)
	}
}

func TestAProbabilityExactlyInTheMiddleGetsTheEvenDigit(t *testing.T) {
	var many []result.Result
	for i := range 18 {
		many = append(many, piece(fmt.Sprintf("test-%d", i), fmt.Sprintf("function %d", i), fmt.Sprintf("f%d-", i), 7))
	}
	best, err := Make(many)
	if err != nil {
		t.Fatal(err)
	}
	if got := *first(best).CorrectedP; best.Questions != 18 || got != 0.2812 {
		t.Errorf("18 questions times 2/128 is 0.28125, and %d questions show %v", best.Questions, got)
	}
	exact := 0.28125
	if got := rounded([]result.Kind{{CorrectedP: &exact}}); *got[0].CorrectedP != 0.2812 || exact != 0.28125 {
		t.Errorf("a kind of work shows %v", *got[0].CorrectedP)
	}
}

func TestOneFunctionHasOneToolAndASecondTestIsAPlus(t *testing.T) {
	r := piece("one", "read", "a", 12)
	r.Arms = append(r.Arms, result.Arm{Name: "stronger", Role: "candidate", Tool: tool})
	r.Comparisons = append(r.Comparisons, pair("stronger", "raw", 12, 100, 40, result.QualityHeld), pair("stronger", "simple", 12, 90, 40, result.QualityHeld))
	stats.Settle(&r)
	best, err := Make([]result.Result{r, jobs("not proven", "not proven", result.QualityHeld), piece("two", "read", "b", 12), piece("three", "write", "c", 12)})
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, c := range best.Choices {
		got[c.Test+"/"+c.Side] = c.Reason + "/" + c.ConfirmedBy
	}
	for side, want := range map[string]string{"one/alpha": "better-side/", "one/stronger": "proven/two", "two/alpha": "proven/one", "three/alpha": "proven/"} {
		if got[side] != want {
			t.Errorf("%s: got %q, want %q", side, got[side], want)
		}
	}
}

func TestARecordingWithoutADownloadIsEvidenceAndNoChoice(t *testing.T) {
	recorded := jobs("more per right result", "not proven", result.QualityHeld)
	recorded.Arms = slices.Clone(recorded.Arms)
	recorded.Arms[2].Tool = &result.Tool{Name: tool.Name, Version: tool.Version}
	best, err := Make([]result.Result{piece("one", "read", "a", 12), recorded})
	if err != nil || len(best.Choices) != 1 || best.Choices[0].Reason != result.LosesJobs {
		t.Errorf("got %+v, %v", best.Choices, err)
	}
}

func TestTheAddedTimeComesFromTheTimesOfTheSameTest(t *testing.T) {
	times := result.Result{ID: "one-speed"}
	for i := range 21 {
		before, after := 10.0, 10+float64(i)
		times.Items = append(times.Items, result.Item{Metrics: result.Ordered[result.Ordered[*float64]]{{Key: elapsed, Value: result.Ordered[*float64]{{Key: "raw", Value: &before}, {Key: "alpha", Value: &after}}}}})
	}
	if got := only(t, piece("one", "read", "a", 12), times); got.AddedMs == nil || got.AddedMs.Median != 10 || got.AddedMs.P95 != 19 {
		t.Errorf("got %+v", got.AddedMs)
	}
	best, err := Make([]result.Result{piece("one", "read", "a", 12), times})
	if err != nil || len(best.Missing) != 0 {
		t.Errorf("got %q, %v with a measurement", best.Missing, err)
	}
	if best, err = Make([]result.Result{piece("one", "read", "a", 12)}); err != nil || len(best.Missing) != 1 {
		t.Errorf("got %q, %v without a measurement", best.Missing, err)
	}
	if got := only(t, piece("one", "read", "a", 12)); got.AddedMs != nil {
		t.Errorf("got %+v without a measurement", got.AddedMs)
	}
}

func TestAToolIsOnOnlyWhenWholeJobsProveThatTheWorkStaysAsGood(t *testing.T) {
	counted := func(verdict string) result.Result {
		r := jobs("not proven", "not proven", verdict)
		r.Comparisons[0].Outcomes[0].Value.Reference = result.Pass{Passed: 132, Total: 140}
		r.Comparisons[0].Outcomes[0].Value.Candidate = result.Pass{Passed: 125, Total: 140}
		return r
	}
	part := counted(result.QualityNotProven)
	part.FirstPart = true
	second := counted(result.QualityNotProven)
	second.ID = "more jobs"
	one, other := piece("one", "read", "a", 12), piece("two", "search", "a", 12)
	for name, row := range map[string]struct {
		results []result.Result
		reason  string
		jobs    string
		says    string
	}{
		"held":                        {[]result.Result{one, counted(result.QualityHeld)}, result.Proven, "jobs", "stayed as good"},
		"better":                      {[]result.Result{one, counted(result.QualityBetter)}, result.Proven, "jobs", "stayed as good"},
		"not proven":                  {[]result.Result{one, counted(result.QualityNotProven)}, result.JobsNotHeld, "jobs", "of 140 whole jobs with Claude 125 were right with it and 132 without it, and that does not exclude a loss."},
		"worse":                       {[]result.Result{one, counted(result.QualityWorse)}, result.LosesJobs, "", "it loses"},
		"only one of two recordings":  {[]result.Result{one, counted(result.QualityHeld), second}, result.JobsNotHeld, "more jobs", "does not exclude a loss"},
		"a first part says nothing":   {[]result.Result{one, part}, result.Candidate, "", "only the first part is recorded"},
		"the tool has more functions": {[]result.Result{one, other, counted(result.QualityNotProven)}, result.JobsNotHeld, "jobs", "These jobs used alpha for all commands, not only for this one."},
	} {
		got := only(t, row.results...)
		if got.Reason != row.reason || (got.State == result.On) != (row.reason == result.Proven) || !strings.Contains(got.Why, row.says) {
			t.Errorf("%s: got %s, %s: %s", name, got.State, got.Reason, got.Why)
		}
		if row.jobs != "" && got.WholeJobs != row.jobs {
			t.Errorf("%s: rests on %q", name, got.WholeJobs)
		}
		if got.Reason == result.JobsNotHeld && got.Check == "" {
			t.Errorf("%s: names no check", name)
		}
	}
	if got := only(t, one, counted(result.QualityNotProven)); strings.Contains(got.Why, "all commands") {
		t.Errorf("a tool with one function: %s", got.Why)
	}
}

func TestACaseAboutSeveralFunctionsSaysNothingAboutOne(t *testing.T) {
	mixed, share := piece("one", "", "a", 12), piece("two", "read", "a", 12)
	share.NoSaving = "it is a share"
	best, err := Make([]result.Result{mixed, share})
	if err != nil || len(best.Choices) != 1 || best.Choices[0].Reason != result.Mixed || best.Questions != 0 {
		t.Errorf("got %+v, %v", best, err)
	}
	other, err := Make([]result.Result{mixed})
	if err != nil || other.Version == best.Version || len(best.Version) != 12 {
		t.Errorf("the version does not follow the results: %q and %q", best.Version, other.Version)
	}
}

func TestAWayWithoutAToolIsJudgedByTheSameRule(t *testing.T) {
	const way = "read --short"
	plain := func(r result.Result) result.Result {
		r.Arms = []result.Arm{{Name: "raw", Role: "baseline"}, {Name: "simple", Role: control, Plain: way}, {Name: "alpha", Role: "candidate", Tool: tool}}
		return r
	}
	text := plain(piece("one", "read", "a", 12))
	text.Comparisons[1] = pair("simple", "raw", 12, 100, 60, result.QualityHeld)
	stats.Settle(&text)
	recorded := func(cost string, firstPart bool) result.Result {
		r := plain(jobs(cost, "not proven", result.QualityHeld))
		r.Comparisons[0].Arm, r.FirstPart = "simple", firstPart
		return r
	}
	for name, one := range map[string]struct {
		results []result.Result
		reason  string
		says    string
	}{
		"no whole jobs":       {[]result.Result{text}, result.Candidate, "Missing: a test in which Claude does whole jobs with " + way + "."},
		"the first part":      {[]result.Result{text, recorded("not proven", true)}, result.Candidate, "Of the test jobs only the first part is recorded"},
		"whole jobs":          {[]result.Result{text, recorded("not proven", false)}, result.Proven, "stayed as good"},
		"dearer in the jobs":  {[]result.Result{text, recorded("more per right result", true)}, result.LosesJobs, "cost"},
		"jobs with the tool":  {[]result.Result{text, jobs("not proven", "not proven", result.QualityHeld)}, result.Candidate, "Missing: a test"},
		"jobs of another way": {[]result.Result{text, func() result.Result { r := recorded("not proven", false); r.Arms[1].Plain = "another"; return r }()}, result.Candidate, "Missing: a test"},
	} {
		best, err := Make(one.results)
		if err != nil || len(best.Plain) != 1 || best.Questions != 2 || slices.ContainsFunc(best.Choices, func(c result.Choice) bool { return c.Plain != "" }) {
			t.Fatalf("%s: got %+v, %v", name, best, err)
		}
		if got := best.Plain[0]; got.Reason != one.reason || got.Plain != way || got.Tool != "" || !strings.Contains(got.Why, one.says) {
			t.Errorf("%s: got %s: %s", name, got.Reason, got.Why)
		}
	}
}

func TestAnAddOnThatAsksSomethingOfTheWholeJobIsJudgedLikeASentence(t *testing.T) {
	recorded := func(edit func(*result.Result)) result.Result {
		r := jobs("not proven", "not proven", result.QualityHeld)
		r.Arms = []result.Arm{
			{Name: "raw", Role: "baseline"},
			{Name: doesNothing, Role: control},
			{Name: "short", Role: "candidate", Asks: "Answer briefly.", Tool: &result.Tool{Name: "short", Version: "1"}},
			{Name: "small", Role: "candidate", Asks: "Change little.", Tool: &result.Tool{Name: "small", Version: "1"}},
		}
		r.Comparisons[0].Arm = "short"
		r.Comparisons[0].Metrics = result.Ordered[result.Paired]{{Key: dollars, Value: size(12, 100, 80)}}
		other := r.Comparisons[0]
		other.Arm, other.Metrics = "small", result.Ordered[result.Paired]{{Key: dollars, Value: size(12, 100, 101)}}
		r.Comparisons = append(r.Comparisons, other)
		for i := range 12 {
			r.Items = append(r.Items, result.Item{ID: fmt.Sprint("project", i)})
		}
		edit(&r)
		stats.Settle(&r)
		return r
	}
	for name, one := range map[string]struct {
		edit         func(*result.Result)
		short, small string
	}{
		"complete":       {func(*result.Result) {}, result.Proven, result.NoSaving},
		"a first part":   {func(r *result.Result) { r.FirstPart = true }, result.FirstPart, result.NoSaving},
		"not known":      {func(r *result.Result) { r.Comparisons[0].Outcomes = lost(result.QualityNotProven) }, result.NoQuality, result.NoSaving},
		"something lost": {func(r *result.Result) { r.Comparisons[0].Outcomes = lost(result.QualityWorse) }, result.NoQuality, result.NoSaving},
	} {
		best, err := Make([]result.Result{recorded(one.edit)})
		if err != nil || len(best.Choices) != 2 || len(best.Plain)+len(best.Sentences) != 0 || best.Questions != 2 {
			t.Fatalf("%s: got %+v, %v", name, best, err)
		}
		if a, b := best.Choices[0], best.Choices[1]; a.Reason != one.short || b.Reason != one.small || a.Asks != "Answer briefly." || (a.State == result.On) != (one.short == result.Proven) {
			t.Errorf("%s: got %s and %s", name, a.Reason, b.Reason)
		}
	}
	unlucky := recorded(func(r *result.Result) {
		r.ID, r.Comparisons[1].PerRightResult = "again", slices.Clone(r.Comparisons[1].PerRightResult)
		r.Comparisons[1].PerRightResult[0].Value.Verdict = "more per right result"
	})
	best, err := Make([]result.Result{recorded(func(*result.Result) {}), unlucky})
	if err != nil || best.Choices[0].Reason != result.Proven {
		t.Errorf("a loss of the other add-on counts for this one: got %+v, %v", best.Choices, err)
	}
}

func TestASentenceIsProvenOnlyByItsOwnWholeJobs(t *testing.T) {
	const text = "Work short."
	recorded := func(edit func(*result.Result)) result.Result {
		r := jobs("not proven", "not proven", result.QualityHeld)
		r.Arms = []result.Arm{{Name: "raw", Role: "baseline"}, {Name: doesNothing, Role: control}, {Name: "sentence", Role: control, Sentence: text}}
		r.Comparisons[0].Arm = "sentence"
		r.Comparisons[0].Metrics = result.Ordered[result.Paired]{{Key: dollars, Value: size(12, 100, 80)}}
		for i := range 12 {
			r.Items = append(r.Items, result.Item{ID: fmt.Sprint("project", i)})
		}
		edit(&r)
		stats.Settle(&r)
		return r
	}
	for name, one := range map[string]struct {
		edit   func(*result.Result)
		reason string
	}{
		"complete":             {func(*result.Result) {}, result.Proven},
		"a first part":         {func(r *result.Result) { r.FirstPart = true }, result.FirstPart},
		"quality is not known": {func(r *result.Result) { r.Comparisons[0].Outcomes = lost(result.QualityNotProven) }, result.NoQuality},
		"nobody checked":       {func(r *result.Result) { r.Comparisons[0].Outcomes = nil }, result.NoQuality},
		"no saving":            {func(r *result.Result) { r.Comparisons[0].Metrics[0].Value = size(12, 80, 100) }, result.NoSaving},
		"few projects":         {func(r *result.Result) { r.Comparisons[0].Metrics[0].Value = size(5, 100, 80) }, result.FewExamples},
		"slower":               {func(r *result.Result) { r.Comparisons[0].PerRightResult[1].Value.Verdict = "more per right result" }, result.LosesJobs},
		"no time":              {func(r *result.Result) { r.Comparisons[0].PerRightResult = r.Comparisons[0].PerRightResult[:1] }, result.Candidate},
		"another model":        {func(r *result.Result) { r.Harness.Model = "another-model" }, result.Candidate},
	} {
		best, err := Make([]result.Result{recorded(one.edit)})
		if err != nil || len(best.Sentences) != 1 || len(best.Choices)+len(best.Plain) != 0 {
			t.Fatalf("%s: got %+v, %v", name, best, err)
		}
		if got := best.Sentences[0]; got.Reason != one.reason || got.Sentence != text || (got.State == result.On) != (one.reason == result.Proven) {
			t.Errorf("%s: got %s, %s: %s", name, got.State, got.Reason, got.Why)
		}
	}
	other := recorded(func(r *result.Result) { r.Arms[2].Sentence, r.ID = "Work slowly.", "other" })
	unlucky := recorded(func(r *result.Result) {
		r.Comparisons[0].PerRightResult[0].Value.Verdict, r.ID = "more per right result", "again"
	})
	best, err := Make([]result.Result{recorded(func(*result.Result) {}), other, unlucky})
	if err != nil || best.Sentences[0].Reason != result.LosesJobs || best.Sentences[1].Reason != result.Proven || best.Questions != 3 {
		t.Errorf("a loss of the same words in another test: got %+v, %v", best.Sentences, err)
	}
}

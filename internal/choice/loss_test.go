package choice

import (
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
	"github.com/versatile-sh/ai-tool-bench/internal/stats"
)

const asked = "questions about facts of a page"

func shorter(edit func(*result.Result)) result.Result {
	r := piece("page", "read a web page", "a", 12)
	c := &r.Comparisons[0]
	c.Outcomes = result.Ordered[result.Quality]{{Key: result.Visible, Value: result.Quality{Verdict: result.QualityWorse}}}
	c.Facts = &result.Facts{Kept: 1550, Wanted: 1570}
	c.FactsByKind = result.Ordered[result.Facts]{
		{Key: "link addresses", Value: result.Facts{Kept: 556, Wanted: 568}},
		{Key: "paragraph starts", Value: result.Facts{Kept: 994, Wanted: 1002}},
	}
	edit(&r)
	stats.Settle(&r)
	return r
}

func complete(edit func(*result.Result)) result.Result {
	r := jobs("not proven", "not proven", result.QualityHeld)
	r.Title, r.Harness.Tasks = "the page is pasted", asked
	price := size(12, 100, 60)
	price.CI95Pct = &[2]float64{-45, -35}
	r.Comparisons[0].Metrics = result.Ordered[result.Paired]{{Key: dollars, Value: price}}
	stats.Settle(&r)
	edit(&r)
	return r
}

func same(*result.Result) {}

func TestANamedLossNeedsWholeJobsThatCostLessAndANameForAllThatIsMissing(t *testing.T) {
	for name, one := range map[string]struct {
		text, jobs func(*result.Result)
		reason     string
	}{
		"all of it":   {same, same, result.WithLoss},
		"no kinds":    {func(r *result.Result) { r.Comparisons[0].FactsByKind = nil }, same, result.NoQuality},
		"half a name": {func(r *result.Result) { r.Comparisons[0].FactsByKind = r.Comparisons[0].FactsByKind[:1] }, same, result.NoQuality},
		"no facts":    {func(r *result.Result) { r.Comparisons[0].Facts, r.Comparisons[0].FactsByKind = nil, nil }, same, result.NoQuality},
		"another check fails too": {func(r *result.Result) {
			r.Comparisons[0].Outcomes.Set("right answers", result.Quality{Verdict: result.QualityNotProven})
		}, same, result.NoQuality},
		"nothing is lost":     {func(r *result.Result) { r.Comparisons[0].Outcomes = lost(result.QualityHeld) }, same, result.Proven},
		"a first part":        {same, func(r *result.Result) { r.FirstPart = true }, result.NoQuality},
		"no lower price":      {same, func(r *result.Result) { r.Comparisons[0].Metrics[0].Value.Verdict = "not proven" }, result.NoQuality},
		"a price by one job":  {same, func(r *result.Result) { r.Comparisons[0].Metrics[0].Value.Stress.Robust = false }, result.NoQuality},
		"quality is not held": {same, func(r *result.Result) { r.Comparisons[0].Outcomes = lost(result.QualityNotProven) }, result.NoQuality},
		"slower":              {same, func(r *result.Result) { r.Comparisons[0].PerRightResult[1].Value.Verdict = "more per right result" }, result.NoQuality},
		"another model":       {same, func(r *result.Result) { r.Harness.Model = "another-model" }, result.NoQuality},
		"jobs without words":  {same, func(r *result.Result) { r.Harness.Tasks = "" }, result.NoQuality},
		"a test for no gain":  {same, func(r *result.Result) { r.NoSaving = "counts nowhere" }, result.NoQuality},
	} {
		got := only(t, shorter(one.text), complete(one.jobs))
		state := map[string]string{result.WithLoss: result.NamedLoss, result.Proven: result.On}[got.Reason]
		if got.Reason != one.reason || got.State != state && got.State != result.Off || (got.Loss != nil) != (one.reason == result.WithLoss) || (got.Saving != nil) != (got.Loss != nil) {
			t.Errorf("%s: got %s, %s: %s", name, got.State, got.Reason, got.Why)
		}
	}
	unlucky := complete(func(r *result.Result) {
		r.ID, r.Comparisons[0].PerRightResult[0].Value.Verdict = "again", "more per right result"
	})
	if got := only(t, shorter(same), complete(same), unlucky); got.State != result.Off || got.Reason != result.NoQuality {
		t.Errorf("a loss in another test of whole jobs: got %s, %s", got.State, got.Reason)
	}
	dear := complete(func(r *result.Result) { r.Comparisons[0].Metrics[0].Value.Verdict = "not proven" })
	begun := complete(func(r *result.Result) { r.ID, r.FirstPart = "begun", true })
	if got := only(t, shorter(same), dear, begun); got.State != result.Off || got.Reason != result.NoQuality {
		t.Errorf("a lower price only in a first part, beside a complete recording: got %s, %s", got.State, got.Reason)
	}
}

func TestATestOfAWholeToolSaysNothingAboutOneOfItsFunctions(t *testing.T) {
	another := piece("another", "list a folder", "b", 12)
	best, err := Make([]result.Result{shorter(same), another, complete(same)})
	if err != nil || first(best).Reason != result.NoQuality {
		t.Errorf("two functions of one tool: got %+v, %v", first(best), err)
	}
	another.Function = ""
	if got := only(t, shorter(same), another, complete(same)); got.Reason != result.WithLoss {
		t.Errorf("a test that mixes functions is no function: got %s", got.Reason)
	}
}

func TestANamedLossSaysWhatIsMissingAndForWhichJobsItIsCheaper(t *testing.T) {
	const missing = "12 of 568 link addresses and 8 of 1,002 paragraph starts are missing"
	got := only(t, shorter(same), complete(same))
	if got.State != result.NamedLoss || got.Loss.Words != missing || len(got.Loss.Parts) != 2 || got.WholeJobs != "jobs" || got.CorrectedP == nil {
		t.Fatalf("got %+v", got)
	}
	if s := got.Saving; s.Test != "jobs" || s.Jobs != asked || s.Metric != dollars || s.Examples != 12 || s.ChangePct > -30 || s.CI95Pct == nil || s.TotalChangePct > -30 || got.TotalChangePct == nil {
		t.Errorf("got %+v", s)
	}
	want := "Won with a named loss: " + missing + ". Whole jobs with Claude cost 40.0% less in 12 independent examples, and their quality held. That is recorded for these jobs only: " + asked + ". The recording is \"the page is pasted\"."
	got.Saving.ChangePct = -40
	if text := (&row{Choice: got}).offer(); text != want {
		t.Errorf("got %q", text)
	}
}

func TestTwoWaysOfOneTestCanBothHaveANamedLoss(t *testing.T) {
	const way = "read --plain"
	text := shorter(func(r *result.Result) {
		r.Arms[1].Plain = way
		r.Comparisons[1].Outcomes, r.Comparisons[1].Facts, r.Comparisons[1].FactsByKind = r.Comparisons[0].Outcomes, r.Comparisons[0].Facts, r.Comparisons[0].FactsByKind
	})
	whole := complete(func(r *result.Result) {
		r.Arms[1].Plain = way
		c := r.Comparisons[0]
		c.Arm = "simple"
		r.Comparisons = append(r.Comparisons, c)
	})
	best, err := Make([]result.Result{text, whole})
	if err != nil || first(best).State != result.NamedLoss || len(best.Plain) != 1 || best.Plain[0].State != result.NamedLoss {
		t.Errorf("got %+v, %v", best, err)
	}
}

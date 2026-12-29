package choice

import (
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
	"github.com/versatile-sh/ai-tool-bench/internal/stats"
)

func handed(edit func(*result.Result)) result.Result {
	r := complete(same)
	r.ID, r.Arms = "handed", arms()
	r.Arms[2].Tool, r.Arms[2].Pasted = &result.Tool{Name: tool.Name, Version: tool.Version}, "page/alpha"
	edit(&r)
	return r
}

func beside(simple, against float64) func(*result.Result) {
	return func(r *result.Result) {
		r.Arms[1].Plain, r.Arms[1].Pasted = "read --plain", "page/simple"
		for _, c := range []result.Comparison{pair("simple", "raw", 12, 100, simple, result.QualityHeld), pair("alpha", "simple", 12, 100, against, result.QualityHeld)} {
			c.Metrics[0].Key = dollars
			r.Comparisons = append(r.Comparisons, c)
		}
		stats.Settle(r)
	}
}

func simpleLoses(verdict string) func(*result.Result) {
	return func(r *result.Result) {
		r.Arms[1].Plain = "read --plain"
		r.Comparisons[0].Outcomes = lost(result.QualityHeld)
		r.Comparisons[1].Outcomes = lost(verdict)
	}
}

func TestTheWholeJobDecidesAboutATextThatIsPastedAndTheTextAloneSaysWhatIsMissing(t *testing.T) {
	keepsAll := func(r *result.Result) { r.Comparisons[0].Outcomes = lost(result.QualityHeld) }
	for name, one := range map[string]struct {
		text, jobs func(*result.Result)
		reason     string
	}{
		"something with a name is missing":  {same, same, result.WithLoss},
		"nothing is missing":                {keepsAll, same, result.Proven},
		"something without a name":          {func(r *result.Result) { r.Comparisons[0].FactsByKind = nil }, same, result.NoQuality},
		"nobody looked what is missing":     {func(r *result.Result) { r.ID = "another" }, same, result.NoQuality},
		"another version":                   {func(r *result.Result) { r.Arms[2].Tool = &result.Tool{Name: "alpha", Version: "2.0"} }, same, result.NoQuality},
		"a first part":                      {keepsAll, func(r *result.Result) { r.FirstPart = true }, result.FirstPart},
		"answers got worse":                 {keepsAll, func(r *result.Result) { r.Comparisons[0].Outcomes = lost(result.QualityWorse); stats.Settle(r) }, result.NoQuality},
		"nobody knows about the answers":    {keepsAll, func(r *result.Result) { r.Comparisons[0].Outcomes = lost(result.QualityNotProven); stats.Settle(r) }, result.NoQuality},
		"one job alone makes it cheaper":    {keepsAll, func(r *result.Result) { r.Comparisons[0].Metrics[0].Value.Stress.Robust = false }, result.Fragile},
		"dearer for a right answer":         {keepsAll, func(r *result.Result) { r.Comparisons[0].PerRightResult[0].Value.Verdict = "more per right result" }, result.LosesJobs},
		"nobody says for which jobs":        {keepsAll, func(r *result.Result) { r.Harness.Tasks = "" }, result.NoQuality},
		"no better than a whole simple way": {simpleLoses(result.QualityHeld), beside(60, 100), result.SimplerWay},
		"better than a whole simple way":    {simpleLoses(result.QualityHeld), beside(90, 60), result.Proven},
		"a simple way that loses something": {simpleLoses(result.QualityWorse), beside(60, 100), result.Proven},
	} {
		best, err := Make([]result.Result{shorter(one.text), handed(one.jobs)})
		if err != nil || len(best.Pasted) == 0 {
			t.Fatalf("%s: got %+v, %v", name, best, err)
		}
		got := best.Pasted[len(best.Pasted)-1]
		state := map[string]string{result.WithLoss: result.NamedLoss, result.Proven: result.On}[got.Reason]
		if got.Reason != one.reason || got.State != state && got.State != result.Off || (got.Loss != nil) != (one.reason == result.WithLoss) {
			t.Errorf("%s: got %s, %s: %s", name, got.State, got.Reason, got.Why)
		}
	}
}

func TestAPastedTextHasALineOfItsOwn(t *testing.T) {
	best, err := Make([]result.Result{shorter(same), handed(same)})
	if err != nil || len(best.Pasted) != 1 || len(best.Choices) != 1 || first(best).Reason != result.WithLoss {
		t.Fatalf("got %+v, %v", best, err)
	}
	got := best.Pasted[0]
	if got.Test != "handed" || got.Pasted != "page/alpha" || got.Function != "read a web page, pasted" || got.ToolHash != hash || got.Metric != dollars || got.Saving.Test != "handed" {
		t.Errorf("got %+v", got)
	}
	if best.Questions != 2 {
		t.Errorf("all questions are corrected together: got %d", best.Questions)
	}
}

func TestAPastedTextNamesTheRecordingInWhichSomebodyPastedIt(t *testing.T) {
	for reason, text := range map[string]func(*result.Result){
		result.WithLoss: same,
		result.Proven:   func(r *result.Result) { r.Comparisons[0].Outcomes = lost(result.QualityHeld) },
	} {
		best, err := Make([]result.Result{shorter(text), handed(same), complete(same)})
		if err != nil || len(best.Pasted) != 1 {
			t.Fatalf("got %+v, %v", best, err)
		}
		if got := best.Pasted[0]; got.Reason != reason || got.WholeJobs != "handed" {
			t.Errorf("%s: got %s with %q", reason, got.Reason, got.WholeJobs)
		}
	}
}

func TestAPastedTextSwitchesOnNoCommand(t *testing.T) {
	keepsAll := func(r *result.Result) { r.Comparisons[0].Outcomes = lost(result.QualityHeld) }
	best, err := Make([]result.Result{shorter(keepsAll), handed(same)})
	if err != nil {
		t.Fatal(err)
	}
	if got := first(best); got.Reason != result.Candidate || got.State != result.Off || got.WholeJobs != "" || !strings.Contains(got.Why, "text that a person pastes") {
		t.Errorf("got %+v", got)
	}
	if got := best.Pasted[0]; got.Reason != result.Proven || got.State != result.On {
		t.Errorf("got %+v", got)
	}
}

func TestALossOnOneKindOfPageSaysNothingAboutTheOtherKind(t *testing.T) {
	worse := func(r *result.Result) {
		r.ID, r.Pages, r.Arms[2].Pages = "forms", result.WithFields, result.WithFields
		r.Comparisons[0].Outcomes = lost(result.QualityWorse)
		stats.Settle(r)
	}
	for kind, reason := range map[string]string{result.WithoutFields: result.WithLoss, "": result.LosesJobs} {
		offered := handed(func(r *result.Result) { r.Arms[2].Pages = kind })
		best, err := Make([]result.Result{shorter(same), offered, handed(worse)})
		if err != nil || len(best.Pasted) != 2 {
			t.Fatalf("%q: got %+v, %v", kind, best.Pasted, err)
		}
		if got := best.Pasted[0]; got.Reason != reason || got.Pages != kind {
			t.Errorf("%q: got %s, %s: %s", kind, got.State, got.Reason, got.Why)
		}
		if got := best.Pasted[1]; got.State != result.Off || got.Pages != result.WithFields {
			t.Errorf("%q: the kind that lost got %s, %s", kind, got.State, got.Reason)
		}
	}
}

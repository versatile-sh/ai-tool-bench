package choice

import (
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

func counted(with, without, of int) result.Ordered[result.Quality] {
	return result.Ordered[result.Quality]{
		{Key: "kept", Value: result.Quality{Verdict: result.QualityHeld, Candidate: result.Pass{Count: result.Count{Passed: 1, Total: 1}, Promise: true}}},
		{Key: "right", Value: result.Quality{
			Verdict: result.QualityHeld, Candidate: result.Pass{Count: result.Count{Passed: with, Total: of}}, Reference: result.Pass{Count: result.Count{Passed: without, Total: 20}},
		}},
	}
}

func TestTheRightJobsComeFromACompleteRecordingWithClaude(t *testing.T) {
	want := result.Right{Test: "jobs", With: 18, Without: 19, Of: 20}
	for name, one := range map[string]struct {
		edit func(*result.Result)
		want *result.Right
	}{
		"complete":            {func(*result.Result) {}, &want},
		"a first part":        {func(r *result.Result) { r.FirstPart = true }, nil},
		"another model":       {func(r *result.Result) { r.Harness.Model = "another-model" }, nil},
		"never used":          {func(r *result.Result) { r.Arms[2].ToolRuns = &result.ToolRuns{} }, nil},
		"nobody checked":      {func(r *result.Result) { r.Comparisons[0].Outcomes = nil }, nil},
		"not the same number": {func(r *result.Result) { r.Comparisons[0].Outcomes = counted(18, 19, 21) }, nil},
	} {
		whole := jobs("not proven", "not proven", result.QualityHeld)
		whole.Harness.Date, whole.Comparisons[0].Outcomes = "2026-12-24", counted(18, 19, 20)
		one.edit(&whole)
		got := only(t, piece("a", "search in files", "a", 12), whole).Right
		if (got == nil) != (one.want == nil) || got != nil && *got != *one.want {
			t.Errorf("%s: got %+v, want %+v", name, got, one.want)
		}
	}
}

func TestTheDayIsThatOfTheNewestRecording(t *testing.T) {
	older, newer := jobs("not proven", "not proven", result.QualityHeld), piece("a", "search in files", "a", 12)
	older.Harness.Date, newer.Harness.Date = "2026-12-23", "2027-01-02"
	best, err := Make([]result.Result{newer, older, piece("b", "list a folder", "b", 12)})
	if err != nil || best.Recorded != "2027-01-02" {
		t.Errorf("got %q, %v", best.Recorded, err)
	}
}

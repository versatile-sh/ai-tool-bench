package report

import (
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

func TestACaseThatClaimsNoSavingIsNotCountedAsOne(t *testing.T) {
	saving := verdictOf(12, 0, improves)
	share := saving
	share.State = result.NoSavingClaimed
	index := Index([]result.Result{{ID: "a", Comparisons: []result.Comparison{saving}}, {ID: "b", NoSaving: "it is a share", Comparisons: []result.Comparison{share}}})
	if index.Verdicts != 1 || index.Luck.Improves != 1 || index.Cases[1].NoSaving == "" {
		t.Errorf("got %+v", index)
	}
	if got := survives(index.Cases[1].Verdicts[0]); got != "no saving is claimed" {
		t.Errorf("got %q", got)
	}
	if !strings.Contains(Page(result.Result{NoSaving: "It is a share."}, nil), "**This test claims no saving.** It is a share.") {
		t.Error("the page does not say it")
	}
}

func TestACaseThatClaimsNoSavingSaysItselfWhatQualityMeans(t *testing.T) {
	all := samples(t)
	r := all[slices.IndexFunc(all, func(r result.Result) bool { return r.ID == "warnings" })]
	r.Harness.Quality = "Not asked: nothing was shortened."
	r.Comparisons = slices.DeleteFunc(slices.Clone(r.Comparisons), func(c result.Comparison) bool { return len(c.Outcomes) > 0 })
	const missing = "- quality was not measured"
	if got := Page(r, nil); !strings.Contains(got, "**Quality first.** Nobody checked") || !strings.Contains(got, missing) {
		t.Error("a saving without a check of quality is not marked")
	}
	r.NoSaving = "It is a share."
	if got := Page(r, nil); !strings.Contains(got, "**Quality.** Not asked: nothing was shortened.\n") || strings.Contains(got, "Nobody checked whether") || strings.Contains(got, missing) {
		t.Error("a share is judged like a saving")
	}
}

func TestTheWordsOfACaseThatClaimsNoSavingAreItsVerdictAndItsLosses(t *testing.T) {
	of := func(says string, lost ...result.Entry[result.Quality]) result.Comparison {
		return result.Comparison{State: result.NoSavingClaimed, Facts: &result.Facts{}, Outcomes: lost, Metrics: result.Ordered[result.Paired]{{Key: "bytes", Value: result.Paired{Says: says}}}}
	}
	for want, c := range map[string]result.Comparison{
		"shorter output": of("shorter output"),
		"no change":      of("no change"),
		"shorter output, but information is missing": of("shorter output", outcome("seen", result.QualityWorse, false)),
	} {
		if got := label(c); got != want {
			t.Errorf("got %q want %q", got, want)
		}
	}
}

func TestThePageOfACaseThatCountsNowhereSaysSo(t *testing.T) {
	const words = "**This result counts nowhere.** "
	if !strings.Contains(Page(result.Result{Apart: "It is there twice."}, nil), words+"It is there twice.") {
		t.Error("the page does not say it")
	}
	if strings.Contains(Page(result.Result{}, nil), words) {
		t.Error("the page of another case says it, too")
	}
}

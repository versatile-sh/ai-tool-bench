package report

import (
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

func count2(wanted, plain, tool int) result.Ordered[int] {
	return result.Ordered[int]{{Key: "wanted", Value: wanted}, {Key: "plain", Value: plain}, {Key: "tool", Value: tool}}
}

func searched() result.Result {
	place := result.Quality{Reference: result.Pass{Count: result.Count{Passed: 2, Total: 3}}, Candidate: result.Pass{Count: result.Count{Passed: 1, Total: 3}}}
	metrics := result.Ordered[result.Paired]{{Key: "tokens", Value: result.Paired{N: 2, Independent: 2}}}
	return result.Result{
		Arms:         []result.Arm{{Name: "plain", Role: "baseline"}, {Name: "tool", Role: "candidate"}},
		AnswerChecks: []result.AnswerCheck{{Name: "right place", Patterns: []string{"{file}:{line}", "a|b"}}, {Name: "right name", Patterns: []string{"{name}"}}},
		Inputs: result.Ordered[result.Input]{
			{Key: "code", Value: result.Input{Kind: "git", URL: "https://example.com/code", Commit: "abc"}},
			{Key: "graph", Value: result.Input{Kind: "made", From: []string{"code"}, Run: "build | tee log"}},
		},
		Made: result.Ordered[result.Made]{{Key: "graph", Value: result.Made{Files: 2, Bytes: 12345}}},
		Items: []result.Item{
			{ID: "one", Answers: []result.Answer{{{Key: "file", Value: []string{"a.go"}}, {Key: "line", Value: []string{"3", "4"}}}, {{Key: "name", Value: []string{"Close"}}}}, AnswersShown: result.Ordered[result.Ordered[int]]{{Key: "right place", Value: count2(3, 2, 1)}}},
			{ID: "two"},
		},
		Comparisons: []result.Comparison{{Arm: "tool", Against: "plain", Groups: result.Ordered[result.Group]{
			{Key: "callers", Value: result.Group{Metrics: metrics, Answers: result.Ordered[result.Quality]{{Key: "right place", Value: place}}}},
			{Key: "other", Value: result.Group{Metrics: metrics}},
		}}},
	}
}

func TestThePageShowsTheRightAnswersAndWhoFoundThem(t *testing.T) {
	p := &page{}
	p.answers(searched())
	for _, want := range []string{
		"## Every item: right place\n\n| Item | plain | tool |",
		"| `one` | 2 of 3 | 1 of 3 |",
		"| `one` | file a.go, line 3 or 4; name Close |",
		"| right place | <code>{file}:{line}</code> or <code>a&#124;b</code> |",
		"written down before any side ran",
	} {
		if !strings.Contains(p.String(), want) {
			t.Errorf("%q is not in\n%s", want, p.String())
		}
	}
	if strings.Contains(p.String(), "`two`") {
		t.Errorf("an item without answers is listed:\n%s", p.String())
	}
	empty := &page{}
	empty.answers(result.Result{Items: []result.Item{{ID: "one"}}})
	if empty.String() != "" {
		t.Errorf("a case without answers shows %q", empty.String())
	}
}

func TestAGroupShowsWhatWasAskedOfIt(t *testing.T) {
	got := groupTable(searched().Comparisons[0])
	if !strings.Contains(got, "| This number alone | right place |") || strings.Contains(got, "Information still visible") {
		t.Errorf("the header is wrong:\n%s", got)
	}
	if !strings.Contains(got, "1 of 3") || !strings.Contains(got, ", against 2 of 3") || !strings.Contains(got, notMeasured+" |") {
		t.Errorf("the counts of a group are missing:\n%s", got)
	}
}

func TestAnInputThatWasMadeNamesItsCommand(t *testing.T) {
	p := &page{}
	p.inputs(searched())
	if got := p.String(); !strings.Contains(got, "| graph | made from code by <code>build &#124; tee log</code> | made twice, same text printed; 2 files, 12,345 bytes |") || !strings.Contains(got, "| code | https://example.com/code | `abc` |") {
		t.Errorf("got\n%s", got)
	}
}

func TestThePageShowsWhatIsNamedWrongly(t *testing.T) {
	r := searched()
	r.Items[0].Neutral = []result.Answer{{{Key: "file", Value: []string{"b.go"}}, {Key: "line", Value: []string{"8"}}}}
	r.AnswerChecks[0].Named, r.AnswerChecks[0].Wrong = []string{"(?P<file>a|b)", "x (?P<file>.*)"}, "wrong places"
	r.Items[0].AnswersWrong = result.Ordered[result.Ordered[int]]{{Key: "right place", Value: result.Ordered[int]{{Key: "plain", Value: 1234}, {Key: "tool", Value: 0}}}}
	r.Standings = []result.Standing{{Arm: "plain", Role: "baseline", Named: result.Ordered[result.Named]{{Key: "right place", Value: result.Named{Named: 1300, Wrong: 1234}}}}}
	r.Comparisons[0].Outcomes = result.Ordered[result.Quality]{{Key: "right place", Value: result.Quality{Verdict: result.QualityWorse, Wrong: &result.Wrong{Reference: 1234, Fewer: 7, More: 1, Equal: 2, SignTestP: 0.0703}}}}
	page := Page(r, nil)
	for _, want := range []string{
		"## Every item: wrong places\n\n| Item | plain | tool |",
		"| `one` | 1,234 | 0 |",
		"| wrong places | <code>(?P&lt;file&gt;a&#124;b)</code> or <code>x (?P&lt;file&gt;.&#42;)</code>, when it is no right answer |",
		"; wrong places: 1,234 of 1,300 named |",
		"| Item | Right answers | Neither right nor wrong |",
		"| `one` | file a.go, line 3 or 4; name Close | file b.go, line 8 |",
		"- wrong places: 0, against 1,234; fewer in 7, more in 1, as many in 2 of the independent items (coin test 0.0703)",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("%q is not in\n%s", want, page)
		}
	}
	if strings.Contains(Page(searched(), nil), "wrong places") {
		t.Error("a case that does not count wrong places shows them")
	}
}

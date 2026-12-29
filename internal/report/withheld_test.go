package report

import (
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

func TestAPageSaysWhyATextIsMissingAndHowToSeeIt(t *testing.T) {
	held := result.Text{Characters: 1234, SHA256: "a", Withheld: result.NamesPerson}
	r := samples(t)[0]
	plain := Page(r, nil)
	if strings.Contains(plain, result.NamesPerson) {
		t.Error("the page speaks of a withheld text, and there is none")
	}
	arm := r.Items[0].Texts[0].Key
	r.Items[0].Texts = append(result.Ordered[[]result.Text](nil), r.Items[0].Texts...)
	r.Items[0].Texts.Set(arm, []result.Text{held})
	got := Page(r, nil)
	for _, want := range []string{
		"A number without a link belongs to a text that holds the e-mail address of a person, so the text is not published.",
		"`go run ./cmd/aibench run " + r.ID + "` writes it to `.cache/withheld/" + r.ID + "/` on your computer.",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("the page does not say %q", want)
		}
	}
	r.Items[0].Texts.Set(r.Items[0].Texts[1].Key, []result.Text{{Characters: 9, SHA256: "b", Withheld: result.Closed}})
	if both := Page(r, nil); !strings.Contains(both, "holds the e-mail address of a person, or that comes from a project without a permissive licence, so") {
		t.Error("the page does not name both reasons")
	}
	if links := strings.Count(plain, "](evidence/") - strings.Count(got, "](evidence/"); links < 1 || strings.Contains(got, "evidence/"+r.ID+"/)") {
		t.Errorf("%d links went away with the text", links)
	}
}

func TestAWithheldTextBehindABrokenPromiseOrAnExhibitIsNamed(t *testing.T) {
	held := result.Text{Characters: 1234, SHA256: "a", Withheld: result.NamesPerson}
	bytes := 4321.0
	r := result.Result{
		ID:       "demo",
		Exhibits: []result.Exhibit{{Title: "x", Source: "s", Text: held}},
		Promises: []result.Promised{
			{Promise: result.Promise{Name: "size", Arm: "tool", Check: "not-longer"}, Count: result.Count{Total: 1}, Broken: []string{"log"}},
			{Promise: result.Promise{Name: "all", Arm: "tool", Check: "identical"}, Count: result.Count{Total: 1}, Broken: []string{"log"}},
		},
		MetricSpecs: []result.Metric{{Name: "bytes"}},
		Standings:   []result.Standing{{Arm: "raw", Role: "baseline"}, {Arm: "tool", Role: "candidate"}},
		Items: []result.Item{{
			ID:       "log",
			Promises: result.Ordered[bool]{{Key: "size"}, {Key: "all"}},
			Metrics:  result.Ordered[result.Ordered[*float64]]{{Key: "bytes", Value: result.Ordered[*float64]{{Key: "raw", Value: &bytes}, {Key: "tool", Value: &bytes}}}},
			Texts:    result.Ordered[[]result.Text]{{Key: "raw", Value: []result.Text{held}}, {Key: "tool", Value: []result.Text{held}}},
			Returned: result.Ordered[result.Text]{{Key: "all", Value: held}},
		}},
	}
	p := &page{}
	p.exhibits(r, nil)
	p.promises(r, nil)
	got := p.String()
	for want, times := range map[string]int{
		"This text holds the e-mail address of a person, so it is not published.":       3,
		"the output has 4,321 bytes, and the original has 4,321":                        1,
		"(what it prints holds the e-mail address of a person, so it is not published)": 1,
		"raw, 1,234 characters.": 1,
		"](evidence/":            0,
		"(nothing)":              0,
	} {
		if strings.Count(got, want) != times {
			t.Errorf("%q is there %d times, want %d:\n%s", want, strings.Count(got, want), times, got)
		}
	}
}

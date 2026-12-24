package report

import (
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

func promise(name string, passed, total int) result.Entry[result.Quality] {
	kept := result.Pass{Count: result.Count{Passed: passed, Total: total}, Promise: true}
	q := result.Quality{Candidate: kept, Verdict: result.QualityHeld}
	if passed < total {
		q.Verdict = result.QualityWorse
	}
	return result.Entry[result.Quality]{Key: name, Value: q}
}

func TestBrokenPromisesAreCountedOnceBehindEveryOtherLoss(t *testing.T) {
	type outcomes = result.Ordered[result.Quality]
	kept, one, other := promise("exit", 3, 3), promise("size", 2, 3), promise("note", 0, 3)
	hidden := outcome("seen", result.QualityWorse, false)
	for _, c := range []struct {
		state    string
		outcomes outcomes
		want     string
	}{
		{result.SavesQualityHeld, outcomes{outcome("seen", "held", false), kept}, "saves in most examples, and quality held"},
		{result.SavesQualityHeld, outcomes{outcome("seen", "held", false), kept, one}, "saves in most examples, but 1 of 2 promises was broken"},
		{result.SavesQualityLost, outcomes{hidden, kept, one, other}, "saves in most examples, but information is missing and 2 of 3 promises were broken"},
		{result.SavesQualityNotProven, outcomes{outcome("seen", result.QualityNotProven, false), one}, "saves in most examples, but quality is not proven and 1 of 1 promises was broken"},
		{result.SavesQualityNotMeasured, outcomes{one, other}, "saves in most examples, but quality was not measured and 2 of 2 promises were broken"},
		{result.CostsMore, outcomes{hidden, one, other}, "costs more in most examples and information is missing and 2 of 2 promises were broken"},
		{result.NoSavingClaimed, outcomes{hidden, one, kept}, "information is missing and 1 of 2 promises was broken"},
		{result.NoSavingClaimed, outcomes{one, kept}, "1 of 2 promises was broken"},
		{result.NoSavingClaimed, outcomes{kept}, "every promise was kept"},
		{result.NoSavingClaimed, outcomes{hidden, kept}, "every promise was kept, but information is missing"},
		{result.SavesQualityHeld, outcomes{outcome("seen", "held", false), outcome("later", result.QualityNotProven, false), one}, "saves in most examples, but quality is not proven (later) and 1 of 1 promises was broken"},
	} {
		says := ""
		if c.state == result.NoSavingClaimed {
			says = "shorter output"
		}
		got := label(result.Comparison{State: c.state, Facts: &result.Facts{}, Outcomes: c.outcomes, Metrics: result.Ordered[result.Paired]{{Key: "bytes", Value: result.Paired{Says: says}}}})
		if got != c.want {
			t.Errorf("got %q want %q", got, c.want)
		}
	}
	row := result.Ordered[result.Pass]{{Key: "seen", Value: hidden.Value.Candidate}, {Key: "exit", Value: kept.Value.Candidate}, {Key: "size", Value: one.Value.Candidate}}
	if got := qualities(row); got != "seen: not measured; promises kept: 1 of 2" {
		t.Errorf("got %q", got)
	}
}

func TestACaseAboutPromisesNeverSpeaksAboutItsCheckedItems(t *testing.T) {
	part := func(name, verdict string) result.Entry[result.Group] {
		return result.Entry[result.Group]{Key: name + " exit", Value: result.Group{Metrics: result.Ordered[result.Paired]{{Key: "bytes", Value: result.Paired{Verdict: verdict}}}}}
	}
	split := result.Comparison{
		Metrics:  result.Ordered[result.Paired]{{Key: "bytes", Value: result.Paired{Verdict: improves}}},
		Outcomes: result.Ordered[result.Quality]{promise("exit", 3, 3)},
		Groups:   result.Ordered[result.Group]{part("with", improves), part("without", "not proven")},
	}
	split.State = result.SavesQualityNotMeasured
	if got := label(split); !strings.HasSuffix(got, "looking only at the items where quality was checked") {
		t.Fatalf("the groups do not differ: %q", got)
	}
	split.State = result.NoSavingClaimed
	if got := label(split); got != "every promise was kept" {
		t.Errorf("got %q", got)
	}
}

func TestEveryBrokenPromiseIsShownWithBothOutputs(t *testing.T) {
	two, one, none := 2.0, 1.0, 0.0
	of := func(id string) result.Ordered[[]result.Text] {
		return result.Ordered[[]result.Text]{{Key: "raw", Value: []result.Text{{File: id + ".raw.txt", Characters: 9}}}, {Key: "tool", Value: []result.Text{{File: id + ".tool.txt", Characters: 4}}}}
	}
	values := func(raw, tool *float64) result.Ordered[result.Ordered[*float64]] {
		return result.Ordered[result.Ordered[*float64]]{{Key: "bytes", Value: result.Ordered[*float64]{{Key: "raw", Value: raw}, {Key: "tool", Value: tool}}}}
	}
	r := result.Result{
		ID: "demo", MetricSpecs: []result.Metric{{Name: "bytes"}},
		Standings: []result.Standing{{Arm: "raw", Role: baseline}, {Arm: "tool", Role: "candidate"}},
		Promises: []result.Promised{
			{Promise: result.Promise{Name: "same exit code", Arm: "tool", Check: "exit-code", Words: "The *same* code.", Where: "https://example.com"}, Count: result.Count{Passed: 1, Total: 2}, Broken: []string{"one"}},
			{Promise: result.Promise{Name: "rest comes back", Arm: "tool", Check: "brought-back", Words: "w", Where: "x"}, Count: result.Count{Passed: 1, Total: 2}, Broken: []string{"two"}},
			{Promise: result.Promise{Name: "never asked", Arm: "tool", Check: "not-longer", Words: "w", Where: "x"}, Broken: []string{}},
			{
				Promise: result.Promise{Name: "never longer", Arm: "tool", Check: "not-longer", Words: "w", Where: "x", Except: map[string]string{"two": "It is about something else.", "three": "no output"}},
				Count:   result.Count{Total: 1}, Broken: []string{"one"},
			},
		},
		Items: []result.Item{
			{
				ID: "one", Commands: result.Ordered[string]{{Key: "raw", Value: "find x | sort"}, {Key: "tool", Value: "tool find x"}},
				ExitCodes: result.Ordered[int]{{Key: "raw", Value: 0}, {Key: "tool", Value: 4}}, Metrics: values(&two, nil), Texts: of("one"),
				Promises: result.Ordered[bool]{{Key: "same exit code", Value: false}, {Key: "rest comes back", Value: true}, {Key: "never longer", Value: false}},
			},
			{
				ID: "two", Commands: result.Ordered[string]{{Key: "raw", Value: "cat y"}, {Key: "tool", Value: "tool cat y"}},
				ExitCodes: result.Ordered[int]{{Key: "raw", Value: 0}, {Key: "tool", Value: 0}}, Metrics: values(&two, &one), Texts: of("two"),
				Promises: result.Ordered[bool]{{Key: "same exit code", Value: true}, {Key: "rest comes back", Value: false}},
				Returned: result.Ordered[result.Text]{{Key: "rest comes back", Value: result.Text{File: "two.returned-1.txt"}}},
			},
			{ID: "three", ExitCodes: result.Ordered[int]{{Key: "raw", Value: 1}, {Key: "tool", Value: 1}}, Metrics: values(&none, &none)},
		},
	}
	long := strings.Repeat("a line\n", 20)
	p := &page{}
	p.promises(r, map[string]string{"one.raw.txt": "found\n", "one.tool.txt": "", "two.raw.txt": long})
	got := p.String()
	for _, want := range []string{
		"| same exit code | tool | “The &#42;same&#42; code.” ([source](https://example.com)) | **1 of 2** | `one` |",
		"| never asked | tool | “w” ([source](x)) | **not asked: no command is about it** |  |",
		"**`one`** <code>find x &#124; sort</code>\n\n- same exit code: the original ends with 0, with tool it ends with 4\n- never longer: the output has 0 bytes, and the original has 6\n",
		"**Not asked**\n\n- `three` about “never longer”: no output\n- `two` about “never longer”: It is about something else\n",
		"raw, [9 characters](evidence/demo/one.raw.txt):\n\n```text\nfound\n```\n\ntool, [4 characters](evidence/demo/one.tool.txt):\n\n```text\n(nothing)\n```",
		"- rest comes back: the command in the note does not show everything that is missing ([what it prints](evidence/demo/two.returned-1.txt))\n",
		"```text\n" + strings.Repeat("a line\n", 12) + "(and so on)\n```",
		"- `one`: tool ends with 4 where the original works\n- `three`: raw prints nothing\n- `three`: tool prints nothing\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("the page does not say %q:\n%s", want, got)
		}
	}
	other := &page{}
	other.promises(result.Result{Items: r.Items}, nil)
	if other.Len() > 0 {
		t.Errorf("a case without promises got a section: %s", other.String())
	}
}

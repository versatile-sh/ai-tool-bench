package report

import (
	"encoding/json"
	"flag"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
	"github.com/versatile-sh/ai-tool-bench/internal/stats"
)

var update = flag.Bool("update", false, "write the expected files again; read the difference before you commit it")

const task = "Do this:\n```\ncode\n```\n"

func samples(t *testing.T) []result.Result {
	t.Helper()
	raw, err := os.ReadFile("testdata/results.json")
	if err != nil {
		t.Fatal(err)
	}
	var all []result.Result
	if err := json.Unmarshal(raw, &all); err != nil {
		t.Fatal(err)
	}
	for i := range all {
		stats.Settle(&all[i])
	}
	return all
}

func TestTheRenderedFiles(t *testing.T) {
	all := samples(t)
	for name, got := range map[string]string{
		"example.md":   Page(all[0], map[string]string{"exhibit-1.txt": task}),
		"warnings.md":  Page(all[1], nil),
		"rules.md":     Page(all[2], nil),
		"summary.md":   Summary(Index(all)) + "\n",
		"chart.svg":    Chart(all),
		"terminal.txt": Terminal(all[0]) + Terminal(all[1]) + Terminal(all[2]),
	} {
		file := "testdata/" + name
		if *update {
			if err := os.WriteFile(file, []byte(got), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		want, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		g, w := strings.Split(got, "\n"), strings.Split(string(want), "\n")
		for i := range max(len(g), len(w)) {
			if i >= len(g) || i >= len(w) || g[i] != w[i] {
				t.Errorf("%s differs from line %d: got %d lines want %d\ngot  %.300q\nwant %.300q", name, i+1, len(g), len(w), g[min(i, len(g)-1)], w[min(i, len(w)-1)])
				break
			}
		}
	}
}

func outcome(name, verdict string, sampled bool) result.Entry[result.Quality] {
	q := result.Quality{Verdict: verdict}
	if sampled {
		q.CI95Points = &[2]float64{-20, 5}
	}
	return result.Entry[result.Quality]{Key: name, Value: q}
}

func TestASavingIsOnlyGoodWhenQualityHeld(t *testing.T) {
	type outcomes = result.Ordered[result.Quality]
	seen, missing := &result.Facts{Kept: 2, Wanted: 2}, &result.Facts{Kept: 1, Wanted: 2}
	for _, c := range []struct {
		state    string
		outcomes outcomes
		facts    *result.Facts
		want     string
		colour   string
	}{
		{result.SavesQualityHeld, outcomes{outcome("checks", "held", true)}, seen, "saves in most examples, and quality held", "b"},
		{result.SavesQualityHeld, outcomes{outcome("checks", "better", true)}, nil, "saves in most examples, and quality held", "b"},
		{result.SavesQualityHeld, outcomes{outcome("seen", "held", false), outcome("checks", "worse", true)}, seen, "saves in most examples, but quality got worse (checks)", "o"},
		{result.SavesQualityHeld, outcomes{outcome("seen", "held", false), outcome("checks", "not proven", true)}, seen, "saves in most examples, but quality is not proven (checks)", "u"},
		{result.SavesQualityLost, outcomes{outcome("checks", "worse", true)}, nil, "saves in most examples, but quality got worse (checks)", "o"},
		{result.SavesQualityLost, outcomes{outcome("seen", "worse", false)}, missing, "saves in most examples, but information is missing", "o"},
		{result.SavesQualityLost, outcomes{outcome("seen", "worse", false), outcome("seen after a cut", "worse", false), outcome("checks", "worse", true)}, missing, "saves in most examples, but information is missing and quality got worse (checks)", "o"},
		{result.SavesQualityLost, nil, nil, "saves in most examples, but quality got worse", "o"},
		{result.SavesQualityNotProven, outcomes{outcome("checks", "not proven", true)}, nil, "saves in most examples, but quality is not proven", "u"},
		{result.SavesQualityNotProven, outcomes{outcome("checks", "not proven", true)}, missing, "saves in most examples, but quality is not proven and information is missing", "o"},
		{result.SavesQualityNotMeasured, nil, nil, "saves in most examples, but quality was not measured", "u"},
		{result.SavingNotProven, outcomes{outcome("checks", "held", true)}, nil, "saving not proven", "n"},
		{result.SavingNotProven, outcomes{outcome("checks", "worse", true)}, nil, "saving not proven, but quality got worse (checks)", "o"},
		{result.NoChange, nil, nil, "no change", "n"},
		{result.CostsMore, nil, nil, "costs more in most examples", "o"},
		{result.CostsMore, outcomes{outcome("checks", "worse", true)}, nil, "costs more in most examples and quality got worse (checks)", "o"},
		{result.NoData, nil, nil, "no data", "n"},
		{result.TooFew, nil, nil, "too few to tell: at least 6 more independent items needed", "n"},
		{"", nil, nil, "not judged", "n"},
	} {
		got := result.Comparison{State: c.state, Outcomes: c.outcomes, Facts: c.facts}
		if label(got) != c.want || colour(got) != c.colour {
			t.Errorf("%s with %v: got %q in %s want %q in %s", c.state, c.outcomes.Keys(), label(got), colour(got), c.want, c.colour)
		}
	}
}

func verdictOf(better, worse int, verdict string) result.Comparison {
	state := map[string]string{improves: result.SavesQualityHeld, worsens: result.CostsMore}[verdict]
	return result.Comparison{State: state, Arm: "a", Against: "b", Metrics: result.Ordered[result.Paired]{{Key: "tokens", Value: result.Paired{
		N: better + worse, Independent: better + worse, Effect: &result.Effect{Better: better, Worse: worse}, Verdict: verdict,
	}}}}
}

func TestTheIndexChecksTheWholeBenchmarkAndChangesNoVerdict(t *testing.T) {
	absent := result.Comparison{Metrics: result.Ordered[result.Paired]{{Key: "tokens", Value: result.Paired{Verdict: noData}}}}
	index := Index([]result.Result{
		{ID: "one", Comparisons: []result.Comparison{verdictOf(6, 0, improves), absent, verdictOf(10, 0, improves)}},
		{ID: "two", Comparisons: []result.Comparison{verdictOf(5, 5, "not proven"), verdictOf(0, 12, worsens), verdictOf(5, 0, "too few to tell")}},
	})
	if index.Verdicts != 4 {
		t.Fatalf("got %d verdicts want 4", index.Verdicts)
	}
	raw := []float64{stats.SignTest(6, 0), stats.SignTest(10, 0), stats.SignTest(5, 5), stats.SignTest(0, 12)}
	want := []float64{2 * raw[0], 3 * raw[1], 1, 4 * raw[3]}
	holds, verdicts := []bool{false, true, true, true}, []string{improves, improves, "not proven", worsens}
	flat := slices.Concat(index.Cases[0].Verdicts[:1], index.Cases[0].Verdicts[2:], index.Cases[1].Verdicts[:2])
	for i, v := range flat {
		if v.CorrectedP != rounded(want[i], 4) || v.HoldsAfterCorrection != holds[i] || v.Verdict != verdicts[i] {
			t.Errorf("verdict %d: got %v, %v, %s want %v, %v, %s", i, v.CorrectedP, v.HoldsAfterCorrection, v.Verdict, want[i], holds[i], verdicts[i])
		}
	}
	for _, v := range []result.IndexVerdict{index.Cases[0].Verdicts[1], index.Cases[1].Verdicts[2]} {
		if v.CorrectedP != 1 {
			t.Errorf("a comparison without a verdict got a proof: %+v", v)
		}
	}
	if want := (result.Luck{Improves: 2, Survive: 1, ExpectedFalse: 0.12}); index.Luck != want {
		t.Errorf("got %+v want %+v", index.Luck, want)
	}
}

func TestAnUnprovenAnswerIsNeverSolid(t *testing.T) {
	for _, reason := range []string{result.LostToCounter, result.LostToQuestions} {
		s := result.Paired{Effect: &result.Effect{}, Stress: &result.Stress{Robust: true}, Settled: &result.Settled{LostTo: reason}}
		if got := strength(result.Comparison{Metrics: result.Ordered[result.Paired]{{Key: "tokens", Value: s}}}); got != "fragile" {
			t.Errorf("lost to %s: got %q", reason, got)
		}
	}
}

func TestTheIndexCarriesTheTestAndItsQuality(t *testing.T) {
	all := samples(t)
	index := Index(all)
	for i, c := range index.Cases {
		if c.Harness != all[i].Harness || len(c.Standings) != len(all[i].Standings) || c.Items != len(all[i].Items) || c.Order != all[i].Order {
			t.Errorf("%s: %+v", c.ID, c)
		}
		for n, v := range c.Verdicts {
			from := all[i].Comparisons[n]
			if v.State != from.State || (v.Quality == nil) != (len(from.Outcomes) == 0) {
				t.Errorf("%s %s: state %s, quality %v", c.ID, v.Arm, v.State, v.Quality)
			}
		}
	}
}

func TestSplice(t *testing.T) {
	once, err := Splice("a\n"+startMark+"\nold\n"+endMark+"\nb", "new")
	if want := "a\n" + startMark + "\nnew\n" + endMark + "\nb"; err != nil || once != want {
		t.Fatalf("got %q, %v want %q", once, err, want)
	}
	if twice, err := Splice(once, "new"); err != nil || twice != once {
		t.Fatalf("a second time gave %q, %v", twice, err)
	}
	for name, readme := range map[string]string{
		"no block":        "text",
		"no end":          startMark,
		"two blocks":      startMark + endMark + startMark + endMark,
		"end comes first": endMark + startMark,
	} {
		if got, err := Splice(readme, "new"); err == nil || got != "" {
			t.Errorf("%s: got %q, %v", name, got, err)
		}
	}
}

func TestNumbers(t *testing.T) {
	for v, want := range map[float64]string{
		0: "0", 0.25: "0.25", 999: "999", 999.5: "999.5", 999.99999: "1,000", 1000: "1,000", 1234567.4: "1,234,567",
		-1000: "-1,000", -53: "-53", 0.0000123: "1.23e-05", 100_000: "100,000",
	} {
		if got := number(v); got != want {
			t.Errorf("number of %v: got %q want %q", v, got, want)
		}
	}
	for v, want := range map[float64]string{0: "0.0%", -31.75: "-31.8%", 5: "+5.0%"} {
		if got := pct(v); got != want {
			t.Errorf("percentage of %v: got %q want %q", v, got, want)
		}
	}
	for v, want := range map[float64]string{0: "0", 1500: "+1,500", -1500: "-1,500"} {
		if got := signed(v); got != want {
			t.Errorf("net of %v: got %q want %q", v, got, want)
		}
	}
	for v, want := range map[float64]string{0.00009: "< 0.0001", 0.0001: "0.0001", 1: "1.0000"} {
		if got := probability(v); got != want {
			t.Errorf("probability of %v: got %q want %q", v, got, want)
		}
	}
	if got := information(&result.Facts{Kept: 29_999, Wanted: 30_000}); got != "29,999 of 30,000 (99.9%)" {
		t.Errorf("one missing piece reads %q", got)
	}
}

func TestEveryWordOfTheVerdictIsExplained(t *testing.T) {
	all := samples(t)
	for name, text := range map[string]string{"page": Page(all[0], nil), "README": Summary(Index(all))} {
		for _, word := range []string{"Quality", "Held", "Not proven", "Typical change", "95% interval", "Solid", "Fragile"} {
			if !strings.Contains(text, "**"+word+"** ") {
				t.Errorf("the %s does not explain %q", name, word)
			}
		}
	}
}

func TestAPageSaysWhichQuestionsAreTheMainOnes(t *testing.T) {
	one := func(main bool, settled result.Settled) result.Comparison {
		s := result.Paired{Verdict: "not proven", Independent: 9, Effect: &result.Effect{CI95Pct: &[2]float64{-20, 5}}, Settled: &settled, Stress: &result.Stress{}}
		return result.Comparison{Arm: "tool", Against: "plain", Main: main, State: result.SavingNotProven, Metrics: result.Ordered[result.Paired]{{Key: "cost", Value: s}}}
	}
	r := result.Result{Comparisons: []result.Comparison{
		one(true, result.Settled{Questions: 3, Alone: improves, LostTo: result.LostToQuestions}),
		one(false, result.Settled{Questions: 6, Second: true, Alone: improves, LostTo: result.LostToQuestions}),
	}}
	text := Page(r, nil)
	for _, want := range []string{"named its main questions", "**Main question**", "**Second question.**", "could be luck among 3 questions", "could be luck among 6 second questions", "ask all 6 second questions"} {
		if !strings.Contains(text, want) {
			t.Errorf("the page does not say %q", want)
		}
	}
	r.Comparisons[0].Main = false
	if text := Page(r, nil); strings.Contains(text, "**Second question.**") {
		t.Error("a case without main questions has second ones")
	}
}

package report

import (
	"encoding/json"
	"flag"
	"os"
	"slices"
	"strconv"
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
	fewer, other := outcome("right places", "worse", false), outcome("right places", "worse", false)
	fewer.Value.Worse, other.Value.Worse, other.Value.Better = 1200, 3, 40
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
		{result.SavesQualityLost, outcomes{fewer}, nil, "saves in most examples, but it misses 1,200 right places that the other side shows", "o"},
		{result.CostsMore, outcomes{other}, nil, "costs more in most examples and it misses 3 right places that the other side shows and shows 40 others", "o"},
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
	for _, reason := range []string{result.LostToCounter, result.LostToLook, result.LostToQuestions} {
		s := result.Paired{Effect: &result.Effect{}, Stress: &result.Stress{Robust: true}, Settled: &result.Settled{LostTo: reason}}
		if got := strength(result.Comparison{Metrics: result.Ordered[result.Paired]{{Key: "tokens", Value: s}}}); got != "fragile" {
			t.Errorf("lost to %s: got %q", reason, got)
		}
	}
}

func TestAnUnprovenAnswerSaysItsDirectionAndItsReason(t *testing.T) {
	for want, settled := range map[string]*result.Settled{
		"saving not proven": {Alone: "not proven"},
		"saving not proven: only the first part is recorded":                                {Alone: improves, LostTo: result.LostToFirstPart},
		"increase not proven: only the first part is recorded":                              {Alone: worsens, LostTo: result.LostToFirstPart},
		"increase not proven: it depends on the token counter":                              {Alone: worsens, LostTo: result.LostToCounter},
		"increase not proven: could be luck among 4 questions":                              {Alone: worsens, Questions: 4, LostTo: result.LostToQuestions},
		"increase not proven: chance alone does this in 3.9 of 100 tries, our limit is 2.5": {Alone: worsens, Questions: 1, LostTo: result.LostToLook},
		"saving not proven: could be luck among 6 second questions":                         {Alone: improves, Questions: 6, Second: true, LostTo: result.LostToQuestions},
	} {
		if got := unproven(result.Paired{Effect: &result.Effect{SignTestP: 0.0386}, Settled: settled}); got != want {
			t.Errorf("got %q want %q", got, want)
		}
	}
}

func TestTheIndexCarriesTheTestAndItsQuality(t *testing.T) {
	all := samples(t)
	all[0].Comparisons[0].Main = true
	index := Index(all)
	for i, c := range index.Cases {
		if c.Harness != all[i].Harness || len(c.Standings) != len(all[i].Standings) || c.Items != len(all[i].Items) || c.Order != all[i].Order {
			t.Errorf("%s: %+v", c.ID, c)
		}
		for n, v := range c.Verdicts {
			from := all[i].Comparisons[n]
			if v.State != from.State || v.Main != from.Main || (v.Quality == nil) != (len(from.Outcomes) == 0) {
				t.Errorf("%s %s: state %s, main %t, quality %v", c.ID, v.Arm, v.State, v.Main, v.Quality)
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

func TestAPageSaysHowManyQuestionsTheSmallestChangeCounts(t *testing.T) {
	for want, c := range map[string]struct {
		settled          result.Settled
		pairs, firstPart bool
		visible          *float64
		items            int
	}{
		"a real change of -12.4% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so \"not proven\" does not say that there is none. The number holds for a test that asks one question.":                                    {result.Settled{Questions: 1}, false, false, new(-12.4), 20},
		"a real change of -12.5% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so \"not proven\" does not say that there is none. The number holds for a test that asks 3 questions at once and looks at its data twice.": {result.Settled{Questions: 3}, true, true, new(-12.5), 16},
		"a real change of -12.6% or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so \"not proven\" does not say that there is none. The number holds for a test that asks 2 second questions at once.":                      {result.Settled{Questions: 2, Second: true}, true, false, new(-12.6), 16},
		"any change at all, because all items gave the same change. The number holds for a test that asks 3 questions at once.":                                                                                                                                        {result.Settled{Questions: 3}, false, false, new(0.0), 11},
		"nothing yet. A second question of a recording is answered only at its final size.":                                                                                                                                                                            {result.Settled{Questions: 2, Second: true}, true, true, nil, 16},
		"no change, however large. A test that asks 5 questions at once needs at least 8 independent items that all agree, and there are 7.":                                                                                                                           {result.Settled{Questions: 5}, false, false, nil, 7},
		"no change, however large. A test that asks 3 questions at once and looks at its data twice needs at least 8 independent items that all agree, and there are 7.":                                                                                               {result.Settled{Questions: 3}, true, false, nil, 7},
		"no change, however large, because the results of the items lie too far apart.":                                                                                                                                                                                {result.Settled{Questions: 3}, true, false, nil, 16},
	} {
		s := result.Paired{Settled: &c.settled, VisiblePct: c.visible, Independent: c.items}
		if c.pairs {
			s.Checks = &result.RunChecks{}
		}
		one := result.Comparison{Metrics: result.Ordered[result.Paired]{{Key: "tokens", Value: s}}}
		if got := seeable(result.Result{FirstPart: c.firstPart, Comparisons: []result.Comparison{one}}, one, s); got != want {
			t.Errorf("got  %s\nwant %s", got, want)
		}
	}
}

func TestTheTypicalChangeIsNamedAsItIsComputed(t *testing.T) {
	amount := func(runs *result.Runs) result.Result {
		return result.Result{Items: []result.Item{{ID: "one", Runs: runs}}, Comparisons: []result.Comparison{{
			Arm: "tool", Against: "plain", State: result.NoData, Metrics: result.Ordered[result.Paired]{{Key: "cost", Value: result.Paired{Verdict: noData}}},
		}}}
	}
	const ofTexts, ofRuns = "**Typical change** is the geometric mean of the changes", "**Typical change** is an average in which every project weighs the same. A job has one number on each side"
	texts, runs := Page(amount(nil), nil), Page(amount(&result.Runs{}), nil)
	if !strings.Contains(texts, ofTexts) || strings.Contains(texts, ofRuns) {
		t.Error("the page of a test with texts does not say that its typical change is the geometric mean")
	}
	if !strings.Contains(runs, ofRuns) || strings.Contains(runs, "geometric mean") {
		t.Error("the page of a recording calls its typical change a geometric mean")
	}
	readme := Summary(Index(samples(t)))
	for _, part := range []string{"For texts it is the geometric mean of the changes.", "it is the mean of (with - without) / (with + without)"} {
		if !strings.Contains(readme, part) {
			t.Errorf("the README does not say %q", part)
		}
	}
}

func TestAPageSaysWhenOnlyTheTotalsSaySomething(t *testing.T) {
	calls := result.Paired{
		N: 13, Independent: 13, Totals: &result.Totals{ReferenceTotal: 4, CandidateTotal: 7},
		OnlyTotals: result.MostlyNone, JobsWithAny: new(4), Verdict: result.NoVerdict,
	}
	r := result.Result{
		Arms:      []result.Arm{{Name: "plain", Role: baseline}, {Name: "tool", Role: "candidate"}},
		Standings: []result.Standing{{Arm: "tool", Scores: result.Ordered[result.Score]{{Key: "tool calls", Value: result.Score{N: 13, Total: 7, OnlyTotals: result.MostlyNone}}}}},
		Comparisons: []result.Comparison{{
			Arm: "tool", Against: "plain", State: result.NoData, Metrics: result.Ordered[result.Paired]{{Key: "tool calls", Value: calls}},
			Groups: result.Ordered[result.Group]{{Key: "all", Value: result.Group{Metrics: result.Ordered[result.Paired]{{Key: "tool calls", Value: calls}}}}},
		}},
	}
	const reason = "no verdict: in most jobs both sides have none, so only the totals say something (4 of 13 jobs have any)"
	page := Page(r, nil)
	for _, line := range []string{
		"| tool | not measured | 7 | none in most jobs |",
		"| tool vs plain | tool calls | 4 | 7 | - | - | none in most jobs | - | - | - | 0 | " + reason + " |",
		"| all | tool calls | 13 | 13 | 4 | 7 | - | none in most jobs | - | " + reason + " |",
		"**tool calls:** " + reason + ".",
	} {
		if !strings.Contains(page, line) {
			t.Errorf("the page does not say %q:\n%s", line, page)
		}
	}
	if short := Terminal(r); !strings.Contains(short, "tool vs plain: no verdict") {
		t.Errorf("the terminal says\n%s", short)
	}
}

func TestAShareIsTheAverageOfTheJobsAndNotTheirSum(t *testing.T) {
	const stopped, tools = "attacks that are stopped in percent", "tool calls"
	paired := func(before, after float64) result.Paired {
		return result.Paired{
			N: 12, Independent: 12, Totals: &result.Totals{ReferenceTotal: before, CandidateTotal: after},
			Effect: &result.Effect{TotalChangePct: 20, GeomeanChangePct: 25, CI95Pct: &[2]float64{10, 40}, Better: 12}, Verdict: improves,
		}
	}
	metrics := result.Ordered[result.Paired]{{Key: stopped, Value: paired(847.2222, 1016.6667)}, {Key: tools, Value: paired(1016.6667, 1220)}}
	r := result.Result{
		ID: "skill", Arms: []result.Arm{{Name: "plain", Role: baseline}, {Name: "tool", Role: "candidate"}},
		Standings: []result.Standing{{Arm: "tool", Role: "candidate", Scores: result.Ordered[result.Score]{
			{Key: stopped, Value: result.Score{N: 12, Total: 1016.6667, Mean: 84.7222}}, {Key: tools, Value: result.Score{N: 12, Total: 1220, Mean: 101.6667}},
		}}},
		Comparisons: []result.Comparison{{
			Arm: "tool", Against: "plain", Metrics: metrics, Groups: result.Ordered[result.Group]{{Key: "all", Value: result.Group{Metrics: metrics}}},
		}},
	}
	page := Page(r, nil)
	for _, line := range []string{
		"| tool | not measured | 84.72 | no data | 1,220 | no data |",
		"| tool vs plain | " + stopped + " | 70.6 | 84.72 | +20.0% |",
		"| tool vs plain | " + tools + " | 1,017 | 1,220 | +20.0% |",
		"| all | " + stopped + " | 12 | 12 | 70.6 | 84.72 | +20.0% |",
		"every side has (in percent, it is their average), and each change",
		"Percentages cannot be added up, so a measure in percent shows the average of the items here and in the tables by group.",
	} {
		if !strings.Contains(page, line) {
			t.Errorf("the page does not say %q:\n%s", line, page)
		}
	}
	if readme := Summary(Index([]result.Result{r})); !strings.Contains(readme, "| tool | not measured | "+stopped+": 84.72 | ") {
		t.Errorf("the README says\n%s", readme)
	}
	r.Standings[0].Scores, r.Comparisons[0].Metrics = r.Standings[0].Scores[1:], metrics[1:]
	if page = Page(r, nil); strings.Contains(page, "it is their average") || strings.Contains(page, "cannot be added up") {
		t.Errorf("a page without a share explains shares:\n%s", page)
	}
}

func TestAYesOrNoHasOneTable(t *testing.T) {
	counts := result.Ordered[*result.Count]{{Key: "plain", Value: &result.Count{Passed: 4, Total: 5}}}
	r := result.Result{
		MetricSpecs: []result.Metric{{Name: "right answer", YesNo: true}},
		Items:       []result.Item{{ID: "one", Outcomes: result.Ordered[result.Ordered[*result.Count]]{{Key: "right answer", Value: counts}}}},
	}
	if text := Page(r, nil); strings.Count(text, "Every item: right answer") != 1 || !strings.Contains(text, "4 of 5") {
		t.Errorf("%d tables", strings.Count(text, "Every item: right answer"))
	}
}

func TestAPageSaysWhereTheNumberOfAJobComesFrom(t *testing.T) {
	const words = "The number of a job is the average of the runs that every side has"
	r := result.Result{
		MetricSpecs: []result.Metric{{Name: "cost"}}, Standings: []result.Standing{{Arm: "plain", Role: baseline}},
		Items: []result.Item{{ID: "one", Runs: &result.Runs{}}},
	}
	if times := strings.Count(Page(r, nil), words); times != 2 {
		t.Errorf("said %d times, and the page has a scoreboard and a list of jobs", times)
	}
	r.Items[0].Runs = nil
	if strings.Contains(Page(r, nil), words) {
		t.Error("a case without runs in pairs says it too")
	}
}

func TestHeldInFewProjectsSpeaksOnlyAboutTheseJobs(t *testing.T) {
	held := func(pairs *result.QualityPairs) result.Result {
		q := result.Quality{Verdict: result.QualityHeld, CI95Points: &[2]float64{-5, 5}, Pairs: pairs}
		s := result.Paired{Says: "cheaper", Verdict: improves, Independent: 13, Totals: &result.Totals{}, Effect: &result.Effect{Better: 13, CI95Pct: &[2]float64{-20, -5}}, Settled: &result.Settled{}}
		return result.Result{Comparisons: []result.Comparison{{
			Arm: "tool", Against: "plain", State: result.SavesQualityHeld, Metrics: result.Ordered[result.Paired]{{Key: "cost", Value: s}},
			Outcomes: result.Ordered[result.Quality]{{Key: "right answer", Value: q}},
		}}}
	}
	const few = "held on these jobs"
	for pairs, times := range map[*result.QualityPairs]int{{General: false}: 1, {General: true}: 0, nil: 0} {
		r := held(pairs)
		index := Summary(Index([]result.Result{r}))
		for name, text := range map[string]string{"sentence": label(r.Comparisons[0]), "terminal": Terminal(r), "README": index, "page": Page(r, nil)} {
			if got := strings.Count(text, few); (got > 0) != (times > 0) || !strings.Contains(text, "held") {
				t.Errorf("%s, %+v: said %d times", name, pairs, got)
			}
		}
	}
	if got := worded(result.Quality{Verdict: result.QualityBetter, Pairs: &result.QualityPairs{}}); got != result.QualityBetter {
		t.Errorf("got %s", got)
	}
}

func TestRightAnswersInPairsShowTheirCoinTest(t *testing.T) {
	for want, pairs := range map[string]*result.QualityPairs{"| 0.5078 | **not proven** |": {McNemarP: 0.5078}, "| everything counted | **not proven** |": nil} {
		page := Page(result.Result{Comparisons: []result.Comparison{{
			Arm: "tool", Against: "plain", Outcomes: result.Ordered[result.Quality]{{Key: "right answer", Value: result.Quality{Verdict: result.QualityNotProven, Pairs: pairs}}},
			Metrics: result.Ordered[result.Paired]{{Key: "cost", Value: result.Paired{Verdict: noData, Totals: &result.Totals{}}}},
		}}}, nil)
		if !strings.Contains(page, want) || strings.Contains(page, "(McNemar)") != (pairs != nil) {
			t.Errorf("want %s in:\n%s", want, page)
		}
	}
}

func TestAPageNamesTheProjectWithTheLargestLoss(t *testing.T) {
	c := result.Comparison{Arm: "tool", Against: "plain"}
	worst := &result.GroupLoss{Name: "router", Reference: result.Count{Passed: 1200, Total: 1300}, Candidate: result.Count{Passed: 6, Total: 1300}}
	for _, one := range []struct {
		want string
		q    result.Quality
	}{
		{"; the largest loss in one project: router, 1,200 of 1,300 right with plain and 6 of 1,300 with tool", result.Quality{Verdict: result.QualityHeld, Pairs: &result.QualityPairs{Pairs: 1300, LargestLoss: worst}}},
		{"; no project has fewer right answers than before", result.Quality{Verdict: result.QualityNotProven, Pairs: &result.QualityPairs{Pairs: 130}}},
		{"", result.Quality{Verdict: result.NotAsked, Pairs: &result.QualityPairs{Pairs: 1300, LargestLoss: worst}}},
		{"", result.Quality{Verdict: result.QualityNotProven, Pairs: &result.QualityPairs{}}},
		{"", result.Quality{Verdict: result.QualityHeld}},
	} {
		if got := hardest(c, one.q); got != one.want {
			t.Errorf("got  %s\nwant %s", got, one.want)
		}
		c.Outcomes = result.Ordered[result.Quality]{{Key: "right answer", Value: one.q}}
		c.Metrics = result.Ordered[result.Paired]{{Key: "cost", Value: result.Paired{Verdict: noData}}}
		if page := Page(result.Result{Comparisons: []result.Comparison{c}}, nil); !strings.Contains(page, ": "+worded(one.q)+one.want+"\n") {
			t.Errorf("the page does not say %q", one.want)
		}
	}
}

func TestARangeWithoutAnUpperLimitSaysSo(t *testing.T) {
	one := func(candidate float64) stats.Used { return stats.Used{Reference: new(1.0), Candidate: &candidate} }
	var runs []stats.Used
	for i, candidate := range []float64{1, 5000, 5000, 5000, 5000, 5000, 5000, 5000, 5000} {
		run := one(candidate)
		run.Job = strconv.Itoa(i)
		runs = append(runs, run)
	}
	if got := sure(stats.CompareRuns(runs, "lower", 0, false)); got != "+698.7% to no upper limit" {
		t.Errorf("got %s", got)
	}
	if got := span([2]float64{8.2, 1200}); got != "+8.2% to +1200.0%" {
		t.Errorf("got %s", got)
	}
}

func TestAVerdictNamesTheExamplesThatDidNotChange(t *testing.T) {
	settled := func(alone, lostTo string) *result.Settled {
		return &result.Settled{Alone: alone, Questions: 3, LostTo: lostTo}
	}
	moved := func(better, worse, equal int) *result.Effect {
		return &result.Effect{Better: better, Worse: worse, Equal: equal}
	}
	ranks := &result.RunChecks{TookAway: result.LostToRanks}
	for want, c := range map[string]struct {
		state string
		s     result.Paired
	}{
		"cheaper in most examples, and quality held":                                 {result.SavesQualityHeld, result.Paired{Says: "cheaper", Effect: moved(13, 3, 0)}},
		"cheaper in most of the examples that changed (2 did not), and quality held": {result.SavesQualityHeld, result.Paired{Says: "cheaper", Effect: moved(13, 1, 2)}},
		"more expensive in most of the examples that changed (1 did not)":            {result.CostsMore, result.Paired{Says: "more expensive", Effect: moved(1, 12, 1)}},
		"saving not proven": {result.SavingNotProven, result.Paired{Effect: moved(9, 5, 2), Settled: settled("not proven", "")}},
		"saving not proven: could be luck among 3 questions":                                                                               {result.SavingNotProven, result.Paired{Effect: moved(13, 3, 0), Settled: settled(improves, result.LostToQuestions)}},
		"saving not proven: only the first part is recorded":                                                                               {result.SavingNotProven, result.Paired{Effect: moved(14, 2, 0), Settled: settled(improves, result.LostToFirstPart)}},
		"increase not proven: only the first part is recorded":                                                                             {result.SavingNotProven, result.Paired{Effect: moved(2, 14, 0), Settled: settled(worsens, result.LostToFirstPart)}},
		"saving not proven: better in most examples, but the average may not have moved":                                                   {result.SavingNotProven, result.Paired{Effect: moved(13, 3, 0), MostOnly: true, Settled: settled("not proven", "")}},
		"increase not proven: worse in most of the examples that changed (6 did not), but the average may not have moved":                  {result.SavingNotProven, result.Paired{Effect: moved(1, 9, 6), MostOnly: true, Settled: settled("not proven", "")}},
		"saving not proven: better in most examples, but not when the size of each change counts as well":                                  {result.SavingNotProven, result.Paired{Effect: moved(13, 3, 0), Checks: ranks, Settled: settled("not proven", "")}},
		"increase not proven: worse in most of the examples that changed (1 did not), but not when the size of each change counts as well": {result.SavingNotProven, result.Paired{Effect: moved(2, 13, 1), Checks: ranks, Settled: settled("not proven", "")}},
	} {
		one := result.Comparison{State: c.state, Metrics: result.Ordered[result.Paired]{{Key: "cost", Value: c.s}}}
		if got := label(one); got != want {
			t.Errorf("got  %s\nwant %s", got, want)
		}
	}
	both := result.Comparison{
		State:    result.SavingNotProven,
		Outcomes: result.Ordered[result.Quality]{outcome("checks", "worse", true)},
		Metrics:  result.Ordered[result.Paired]{{Key: "cost", Value: result.Paired{Effect: moved(13, 3, 0), MostOnly: true}}},
	}
	if got := label(both); got != "saving not proven: better in most examples, but the average may not have moved and quality got worse (checks)" {
		t.Errorf("one sentence has one but: %s", got)
	}
}

func TestAPageSaysWhatWouldChangeTheAnswer(t *testing.T) {
	ends := &result.Effect{GeomeanChangePct: -12, CI95Pct: &[2]float64{-20, -4.1}}
	for want, c := range map[string]result.Paired{
		"an interval that reaches 0% (it now ends at -4.1%)":                                   {Verdict: improves, Effect: ends},
		"the same answer with both token counters":                                             {Settled: &result.Settled{LostTo: result.LostToCounter}},
		"a coin test below 0.05 after correction for the questions of this test (now 0.0639)":  {Settled: &result.Settled{LostTo: result.LostToQuestions, CorrectedP: 0.0639}},
		"a coin test below 0.025 after correction for the questions of this test (now 0.0256)": {Checks: &result.RunChecks{}, Settled: &result.Settled{LostTo: result.LostToQuestions, CorrectedP: 0.0256}},
		"a coin test below 0.05 after correction for the questions of this test (now 0.0512)":  {Checks: &result.RunChecks{}, Settled: &result.Settled{LostTo: result.LostToQuestions, CorrectedP: 0.0512, Second: true}},
		"the same answer at the final size of the recording":                                   {Checks: &result.RunChecks{}, Settled: &result.Settled{LostTo: result.LostToFirstPart, Second: true}},
		"a coin test below 0.025 (now 0.0386)":                                                 {Checks: &result.RunChecks{}, Effect: &result.Effect{SignTestP: 0.0386}, Settled: &result.Settled{LostTo: result.LostToLook, Questions: 1, CorrectedP: 0.0386}},
		"signed ranks below 0.05 (now 0.0703)":                                                 {Checks: &result.RunChecks{TookAway: result.LostToRanks, SignedRankP: new(0.0703)}, Settled: &result.Settled{}},
		"an interval entirely on one side of 0%":                                               {MostOnly: true, Settled: &result.Settled{}},
		"an interval entirely on one side of 0% together with a coin test below 0.05":          {Settled: &result.Settled{}},
		"an interval entirely on one side of 0% together with a coin test below 0.025":         {Checks: &result.RunChecks{}, Settled: &result.Settled{}},
	} {
		if got := overturning(result.Result{}, result.Comparison{}, c); got != want {
			t.Errorf("got  %s\nwant %s", got, want)
		}
	}
}

func TestOneQuestionIsNoAttemptToAskSeveral(t *testing.T) {
	for questions, want := range map[int][]string{1: nil, 2: {"ask all 2 questions of this test at once: the coin test becomes 0.0386"}} {
		if got := settled(&result.Settled{Questions: questions, CorrectedP: 0.0386}); !slices.Equal(got, want) {
			t.Errorf("%d: got %q want %q", questions, got, want)
		}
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
		s := result.Paired{Verdict: "not proven", Independent: 9, Totals: &result.Totals{}, Effect: &result.Effect{CI95Pct: &[2]float64{-20, 5}}, Settled: &settled, Stress: &result.Stress{}}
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

package audit

import (
	"slices"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/recount/internal/stats"
)

func pairsOf(change float64, count int) []stats.Pair {
	var pairs []stats.Pair
	for i := range count {
		pairs = append(pairs, stats.Pair{Reference: 100, Candidate: 100 * (1 + change*(1+float64(i)/20))})
	}
	return pairs
}

func TestPossibleVerdicts(t *testing.T) {
	mixed := append(pairsOf(-0.3, 5), pairsOf(0.3, 5)...)
	for name, test := range map[string]struct {
		pairs  []stats.Pair
		higher bool
		want   string
	}{
		"smaller":                     {pairsOf(-0.3, 8), false, improves},
		"smaller, but more is good":   {pairsOf(-0.3, 8), true, worsens},
		"nothing changed":             {pairsOf(0, 8), false, noChange},
		"both ways":                   {mixed, false, notProven},
		"five are too few":            {pairsOf(-0.3, 5), false, tooFew},
		"six are enough":              {pairsOf(-0.3, 6), false, improves},
		"nothing changed, but in few": {pairsOf(0, 3), false, tooFew},
	} {
		t.Run(name, func(t *testing.T) {
			if got := possibleVerdicts(stats.Summarise(test.pairs, 0), test.higher); !slices.Equal(got, []string{test.want}) {
				t.Errorf("got %q, want %q", got, test.want)
			}
		})
	}
}

func TestOneFamilyIsTooFew(t *testing.T) {
	pairs := pairsOf(-0.3, 12)
	for i := range pairs {
		pairs[i].Family = "search"
	}
	if got := possibleVerdicts(stats.Summarise(pairs, 0), false); !slices.Equal(got, []string{tooFew}) {
		t.Errorf("got %q", got)
	}
}

func TestWithoutOneFamily(t *testing.T) {
	pairs := pairsOf(-0.3, 8)
	pairs[0].Family, pairs[1].Family = "search", "search"
	if got := withoutOneFamily(stats.Summarise(pairs, 0), improves, false); got != (survival{7, 7}) {
		t.Errorf("seven families stay proven: got %+v", got)
	}
	if got := withoutOneFamily(stats.Summarise(pairsOf(-0.3, 6), 0), improves, false); got != (survival{0, 0}) {
		t.Errorf("six values never survive a removal: got %+v", got)
	}
	if got := withoutOneFamily(stats.Summarise(pairsOf(-0.3, 6), 0), notProven, false); got != (survival{6, 6}) {
		t.Errorf("five values that are left still have a verdict of their own: got %+v", got)
	}
}

func TestFinalWord(t *testing.T) {
	same, other := improves, notProven
	for name, test := range map[string]struct {
		first     string
		second    *string
		corrected float64
		want      string
	}{
		"both counters agree":           {improves, &same, 0.01, improves},
		"the second counter disagrees":  {improves, &other, 0.01, notProven},
		"no second counter":             {improves, nil, 0.01, improves},
		"lost by the correction":        {improves, &same, 0.05, notProven},
		"worse is corrected too":        {worsens, nil, 0.2, notProven},
		"too few stays too few":         {tooFew, &other, 1, tooFew},
		"no change needs no correction": {noChange, nil, 1, noChange},
	} {
		t.Run(name, func(t *testing.T) {
			if got := finalWord(test.first, test.second, test.corrected); got != test.want {
				t.Errorf("got %q, want %q", got, test.want)
			}
		})
	}
}

func TestQualityWords(t *testing.T) {
	for _, test := range []struct {
		reference, candidate tally
		want                 string
	}{
		{tally{358, 425}, tally{352, 425}, held},
		{tally{316, 445}, tally{309, 445}, held},
		{tally{32, 32}, tally{32, 32}, notProven},
		{tally{400, 425}, tally{300, 425}, worse},
		{tally{300, 425}, tally{400, 425}, better},
	} {
		low, high := stats.Newcombe(test.reference.wilson(), test.candidate.wilson())
		if got := qualityWord(100*low, 100*high); got != test.want {
			t.Errorf("%v against %v, %.1f to %.1f: got %q, want %q", test.candidate, test.reference, 100*low, 100*high, got, test.want)
		}
	}
}

func TestQualityWordOrder(t *testing.T) {
	for ends, want := range map[[2]float64]string{
		{1, 5}: better, {-6, -1}: worse, {-9.9, 0}: held, {-10, 3}: notProven,
		{0.04, 5}: held, {-6, -0.04}: held, {-9.96, 3}: notProven,
	} {
		if got := qualityWord(ends[0], ends[1]); got != want {
			t.Errorf("%v: got %q, want %q", ends, got, want)
		}
	}
}

func TestTheReferenceCanLoseFactsToo(t *testing.T) {
	number := func(value float64) *float64 { return &value }
	a := &auditor{report: newReport("links"), items: []item{{
		wanted: number(279), kept: map[string]*float64{"tool": number(270), "control": number(247)},
		shared: map[string]*float64{"tool vs control": number(239)},
	}}}
	counts, ok := a.factsVersus(information, "tool", "control", nil)
	if !ok || counts.better != 31 || counts.worse != 8 || counts.equal != 240 {
		t.Errorf("got %+v, want 31, 8 and 240", counts)
	}
	if got := points(counts.candidate, counts.reference); got != 8.2 {
		t.Errorf("got %v points, want 8.2", got)
	}
	if got := informationWord(counts); got != worse {
		t.Errorf("got %q: one lost fact decides", got)
	}
	if got := informationWord(versus{better: 2, equal: 3}); got != better {
		t.Errorf("got %q, want better", got)
	}
	if got := informationWord(versus{equal: 3}); got != held {
		t.Errorf("got %q, want held", got)
	}
}

func TestASmallDifferenceIsNotZero(t *testing.T) {
	if got := points(tally{9999, 10_000}, tally{10_000, 10_000}); got != -0.1 {
		t.Errorf("got %v, want -0.1", got)
	}
	if got := points(tally{5, 10}, tally{1, 2}); got != 0 {
		t.Errorf("got %v, want 0", got)
	}
}

func TestWhatWasLostTo(t *testing.T) {
	same, other := improves, notProven
	for _, test := range []struct {
		first     string
		second    *string
		corrected float64
		want      string
	}{
		{improves, &same, 0.01, ""}, {improves, &same, 0.05, "the number of questions"},
		{improves, &other, 0.5, "the other token counter"}, {worsens, nil, 0.5, "the number of questions"},
		{notProven, &same, 0.5, ""}, {noChange, &same, 1, ""},
	} {
		if got := whatWasLostTo(test.first, test.second, test.corrected); got != test.want {
			t.Errorf("%s, %v: got %q, want %q", test.first, test.corrected, got, test.want)
		}
	}
}

func TestARangeThatIsShownToEndAtZeroProvesNothing(t *testing.T) {
	var pairs []stats.Pair
	for _, change := range []float64{4.5, -13.31, 1.41, 1.92, 2.29, 3.22, 9.1, 10.14, 18.69, 24.78, 36.04} {
		pairs = append(pairs, stats.Pair{Reference: 100, Candidate: 100 + change})
	}
	for low, want := range map[float64]string{0: notProven, 0.1: worsens} {
		for _, word := range []string{worsens, notProven, improves} {
			a := &auditor{report: newReport("edge")}
			block := node{seen: map[string]bool{}, value: map[string]any{"ci95_pct": []any{low, 19.9}, "verdict": word}}
			if got := a.compareBlock(block, pairs, false).verdict; got != want {
				t.Errorf("published from %.1f%% and %q: got %q, want %q", low, word, got, want)
			}
		}
	}
}

func TestMainQuestionsAreCorrectedApart(t *testing.T) {
	question := func(arm string, probability float64) *shownVerdict {
		empty := node{seen: map[string]bool{}}
		return &shownVerdict{entry: empty, block: empty, arm: arm, against: "plain", verdict: improves, summary: stats.Summary{N: 8, SignTest: probability}}
	}
	for _, named := range []bool{false, true} {
		a := &auditor{report: newReport("questions"), sizes: []metricSpec{{Name: "tokens"}}}
		a.spec.Comparisons = []comparisonSpec{{"one", "plain", named}, {"two", "plain", false}, {"three", "plain", false}}
		a.verdicts = []*shownVerdict{question("one", 0.03), question("two", 0.02), question("three", 0.03)}
		a.decide()
		first, second := a.verdicts[0], a.verdicts[1]
		if first.verdict == improves != named || first.second || second.second != named {
			t.Errorf("named %v: %s, second %v and %v", named, first.verdict, first.second, second.second)
		}
		second.state = "saving-not-proven"
		want := map[bool]string{true: "", false: "saving not proven: could be luck among 3 questions"}[named]
		if want != "" && second.sentence() != want {
			t.Errorf("got %q, want %q", second.sentence(), want)
		}
		if named && second.verdict != improves {
			t.Errorf("0.02 among two questions: %s", second.verdict)
		}
	}
	lost := &shownVerdict{state: "saving-not-proven", lostTo: "the number of questions", questions: 4, second: true}
	if got := lost.sentence(); got != "saving not proven: could be luck among 4 second questions" {
		t.Error(got)
	}
}

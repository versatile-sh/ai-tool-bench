package audit

import "testing"

func TestWordsOfAProvenVerdict(t *testing.T) {
	for _, test := range []struct{ metric, board, lower, higher string }{
		{"tokens", "Command output", "shorter output", "longer output"},
		{"tokens_cl100k", "Reply style", "shorter reply", "longer reply"},
		{"bytes", "Change review", "shorter diff", "longer diff"},
		{"tokens", "Web page reading", "shorter page", "longer page"},
		{"tokens", "Data format", "shorter text", "longer text"},
		{"tokens_after_host_cut", "Command output", "shorter output after the cut of the host", "longer output after the cut of the host"},
		{"tokens_after_preview", "Command output", "shorter output after the cut of the host", "longer output after the cut of the host"},
		{"cost in dollars", "Whole jobs", "cheaper job", "more expensive job"},
		{"cost", "Coding skill", "cheaper", "more expensive"},
		{"latency in ms", "Whole jobs", "faster", "slower"},
		{"processor time in ms", "Waiting time", "faster", "slower"},
		{"peak memory in MB", "Waiting time", "less memory", "more memory"},
		{"code size", "Whole jobs", "smaller code", "larger code"},
		{"all tokens", "Whole jobs", "fewer tokens in total", "more tokens in total"},
		{"turns", "Whole jobs", "fewer turns", "more turns"},
		{"tokens given to the model", "Command output", "fewer tokens given to the model", "more tokens given to the model"},
	} {
		less, more := metricSpec{Name: test.metric}, metricSpec{Name: test.metric, Better: "higher"}
		for _, one := range []struct {
			metric        metricSpec
			verdict, want string
		}{
			{less, improves, test.lower}, {less, worsens, test.higher}, {more, improves, test.higher}, {more, worsens, test.lower},
			{less, notProven, ""}, {less, tooFew, ""}, {less, noChange, ""},
		} {
			if got := wordsFor(one.metric, test.board, one.verdict); got != one.want {
				t.Errorf("%s on %s, %s: got %q, want %q", test.metric, test.board, one.verdict, got, one.want)
			}
		}
	}
}

func TestStateAndSentence(t *testing.T) {
	sampled := func(words ...string) []check {
		var checks []check
		for i, word := range words {
			checks = append(checks, check{name: []string{"tests", "attacks"}[i], word: word})
		}
		return checks
	}
	mixed := []check{{"tests", held, false, nil}, {"attacks", notProven, false, nil}, {"speed", notProven, false, nil}, {"style", worse, false, nil}}
	missing := []check{{information, worse, true, nil}, {inPreview, worse, true, nil}}
	for _, test := range []struct {
		saving, quality, alone, lostTo string
		checks                         []check
		state, sentence                string
	}{
		{improves, better, "", "", nil, "saves-quality-held", "shorter in most examples, and quality held"},
		{improves, held, "", "", sampled(held, better), "saves-quality-held", "shorter in most examples, and quality held"},
		{improves, held, "", "", sampled(held, notProven), "saves-quality-held", "shorter in most examples, but quality is not proven (attacks)"},
		{improves, worse, "", "", sampled(worse, worse), "saves-quality-lost", "shorter in most examples, but quality got worse (tests) and quality got worse (attacks)"},
		{improves, worse, "", "", sampled(worse, notProven), "saves-quality-lost", "shorter in most examples, but quality got worse (tests)"},
		{improves, held, "", "", mixed[:3], "saves-quality-held", "shorter in most examples, but quality is not proven (attacks, speed)"},
		{improves, held, "", "", mixed, "saves-quality-held", "shorter in most examples, but quality is not proven (attacks, speed) and quality got worse (style)"},
		{improves, worse, "", "", missing, "saves-quality-lost", "shorter in most examples, but information is missing"},
		{improves, notProven, "", "", sampled(notProven, notProven), "saves-quality-not-proven", "shorter in most examples, but quality is not proven"},
		{improves, "", "", "", nil, "saves-quality-not-measured", "shorter in most examples, but quality was not measured"},
		{worsens, held, "", "", sampled(held), "costs-more", "shorter in most examples"},
		{worsens, held, "", "", sampled(held, worse), "costs-more", "shorter in most examples and quality got worse (attacks)"},
		{worsens, worse, "", "", missing, "costs-more", "shorter in most examples and information is missing"},
		{notProven, held, notProven, "", nil, "saving-not-proven", "saving not proven"},
		{notProven, worse, improves, "the other token counter", missing, "saving-not-proven", "saving not proven: it depends on the token counter, but information is missing"},
		{notProven, held, improves, "the number of questions", nil, "saving-not-proven", "saving not proven: could be luck among 3 questions"},
		{notProven, worse, worsens, "the number of questions", sampled(worse), "saving-not-proven", "increase not proven: could be luck among 3 questions, but quality got worse (tests)"},
		{noChange, held, "", "", nil, "no-change", "no change"},
		{noChange, worse, "", "", missing, "no-change", "no change, but information is missing"},
		{noData, "", "", "", nil, "no-data", "no data"},
		{tooFew, "", "", "", nil, "too-few-to-tell", "too few to tell: at least 6 more independent items needed"},
	} {
		shown := &shownVerdict{verdict: test.saving, alone: test.alone, lostTo: test.lostTo, questions: 3, checks: test.checks}
		if proven(test.saving) {
			shown.says = "shorter"
		}
		shown.state = stateOf(test.saving, test.quality)
		if shown.state != test.state || shown.sentence() != test.sentence {
			t.Errorf("%s and %q: got %s, %q; want %s, %q", test.saving, test.quality, shown.state, shown.sentence(), test.state, test.sentence)
		}
	}
}

func TestACaseAboutPromisesSaysOnlyWhatHappenedToThem(t *testing.T) {
	missing := []check{{information, worse, true, nil}}
	for want, shown := range map[string]*shownVerdict{
		"every promise was kept":                                 {promised: 7},
		"every promise was kept, but information is missing":     {promised: 7, checks: missing},
		"1 of 2 promises was broken":                             {promised: 2, broken: 1},
		"information is missing and 2 of 7 promises were broken": {promised: 7, broken: 2, checks: missing},
	} {
		shown.state, shown.verdict, shown.says = unclaimed, improves, "shorter output"
		if got := shown.sentence(); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}

func TestTheItemsWithAQualityCheckDecide(t *testing.T) {
	with := &shownVerdict{verdict: notProven}
	for without, want := range map[string]string{
		improves: "saving not proven, looking only at the items where quality was checked", notProven: "saving not proven",
	} {
		shown := &shownVerdict{verdict: improves, with: with, without: &shownVerdict{verdict: without}}
		shown.state = stateOf(shown.saving().verdict, held)
		if got := shown.sentence(); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}

func TestACaseThatClaimsNoSaving(t *testing.T) {
	for word, want := range map[string]string{improves: "fewer lines", noChange: noChange, notProven: notProven} {
		shown := &shownVerdict{state: unclaimed, verdict: word, says: wordsFor(metricSpec{Name: "lines"}, "", word)}
		if got := shown.sentence(); got != want {
			t.Errorf("%s: got %q, want %q", word, got, want)
		}
	}
	one := &decidingVerdict{audited: &auditor{spec: caseFile{NoSaving: "a share"}}, shown: &shownVerdict{verdict: improves}}
	if one.tested() {
		t.Error("a case without a claim was tested")
	}
}

func TestNumbersOfTheTables(t *testing.T) {
	for value, want := range map[float64]string{5: "5", 999: "999", 1000: "1,000", 1981479: "1,981,479", 0.0588: "0.0588", 1234.5: "1,234.5"} {
		if got := grouped(value); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
	for value, want := range map[float64]string{-31.84: "-31.8%", 0.04: "0.0%", -0.04: "0.0%", 7: "+7.0%"} {
		if got := percent(value); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}

func TestTheLastColumnOfACaseThatClaimsNoSaving(t *testing.T) {
	for _, verdict := range []string{improves, notProven, tooFew} {
		one := &decidingVerdict{audited: &auditor{spec: caseFile{NoSaving: "a share"}}, shown: &shownVerdict{verdict: verdict}}
		if words := one.survives(); words != "no saving is claimed" {
			t.Errorf("%s: %q", verdict, words)
		}
	}
}

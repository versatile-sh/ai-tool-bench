package stats

import (
	"math"
	"testing"
)

func near(t *testing.T, label string, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > 1e-9 {
		t.Errorf("%s: got %v, want %v", label, got, want)
	}
}

func TestSummarise(t *testing.T) {
	summary := Summarise([]Pair{{Reference: 100, Candidate: 50}, {Reference: 100, Candidate: 200}, {Reference: 10, Candidate: 10}, {Reference: 100, Candidate: 25}}, 0)
	near(t, "reference total", summary.ReferenceTotal, 310)
	near(t, "candidate total", summary.CandidateTotal, 285)
	near(t, "total change", summary.Total, 100*(285.0/310-1))
	near(t, "median change", summary.Median, -25)
	near(t, "typical change", summary.Typical, 100*(math.Pow(0.25, 0.25)-1))
	near(t, "sign test", summary.SignTest, 1)
	if summary.N != 4 || summary.Counts != (Counts{2, 1, 1}) {
		t.Errorf("wrong counts: %+v", summary)
	}
}

func TestAFamilyCountsOnce(t *testing.T) {
	summary := Summarise([]Pair{
		{Reference: 100, Candidate: 25, Family: "log"},
		{Reference: 100, Candidate: 100, Family: "log"},
		{Reference: 100, Candidate: 50},
		{Reference: 100, Candidate: 200},
	}, 0)
	if summary.N != 4 || summary.Counts != (Counts{2, 1, 0}) {
		t.Errorf("wrong counts: %+v", summary)
	}
	near(t, "typical change over families", summary.Typical, 100*(math.Pow(0.5, 1.0/3)-1))
	near(t, "median of the families", summary.Median, -50)
	near(t, "sign test", summary.SignTest, 1)
}

func TestAChangeBelowTheSmallestDoesNotVote(t *testing.T) {
	var texts []Pair
	var runs []Run
	before, after := 1000.0, []float64{990, 990.1, 1000, 1009.9, 1010, 980}
	for i := range after {
		texts = append(texts, Pair{Reference: before, Candidate: after[i]})
		runs = append(runs, Run{Job: string(rune('a' + i)), Reference: &before, Candidate: &after[i]})
	}
	for name, summarise := range map[string]func(smallest float64) Summary{
		"texts": func(smallest float64) Summary { return Summarise(texts, smallest) },
		"runs":  func(smallest float64) Summary { return SummariseRuns(runs, smallest).Summary },
	} {
		every, enough := summarise(0), summarise(0.01)
		if every.Counts != (Counts{3, 2, 1}) || enough.Counts != (Counts{2, 1, 3}) {
			t.Errorf("%s: got %+v without a limit and %+v with 1 percent", name, every.Counts, enough.Counts)
		}
		near(t, name+": the average keeps every change", enough.Typical, every.Typical)
	}
	near(t, "the ranks of three votes", SummariseRuns(runs, 0.01).SignedRanks, SignedRanks([]float64{-0.02, 0.01, -0.03}))
}

func TestSignTest(t *testing.T) {
	for _, test := range []struct {
		first, second int
		want          float64
	}{{0, 0, 1}, {1, 0, 1}, {5, 5, 1}, {10, 0, 2.0 / 1024}, {0, 9, 2.0 / 512}, {10, 1, 24.0 / 2048}, {8, 4, 1588.0 / 4096}} {
		near(t, "sign test", SignTest(test.first, test.second), test.want)
	}
}

func TestMedian(t *testing.T) {
	near(t, "odd", Median([]float64{9, 1, 5}), 5)
	near(t, "even", Median([]float64{9, 1, 5, 6}), 5.5)
}

func TestRoundSendsATieToTheEvenDigit(t *testing.T) {
	near(t, "down", Round(-1546.25, 1), -1546.2)
	near(t, "up", Round(-221.75, 1), -221.8)
}

func TestUsable(t *testing.T) {
	if (Pair{Candidate: 5}).Usable() || (Pair{Reference: 5}).Usable() || !(Pair{Reference: 1, Candidate: 5}).Usable() {
		t.Error("a pair is usable only when both values are above zero")
	}
}

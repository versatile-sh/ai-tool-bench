package stats

import (
	"encoding/json"
	"math"
	"reflect"
	"slices"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

func measuredAs(verdict string, better, worse int) result.Paired {
	return result.Paired{N: better + worse, Independent: better + worse, Verdict: verdict, Effect: &result.Effect{Better: better, Worse: worse}}
}

func metrics(name string, first result.Paired, other ...result.Paired) result.Ordered[result.Paired] {
	all := result.Ordered[result.Paired]{{Key: name, Value: first}}
	if len(other) > 0 {
		all.Set("tokens_cl100k", other[0])
	}
	return all
}

func TestAVerdictNeedsBothTokenCounters(t *testing.T) {
	sure := measuredAs(improves, 12, 0)
	for name, c := range map[string]struct {
		metrics      result.Ordered[result.Paired]
		want, lostTo string
		p            float64
	}{
		"one counter":                   {metrics("tokens", sure), improves, "", SignTest(12, 0)},
		"both agree":                    {metrics("tokens", sure, measuredAs(improves, 11, 1)), improves, "", SignTest(11, 1)},
		"the other proves nothing":      {metrics("tokens", sure, measuredAs(notProven, 7, 5)), notProven, result.LostToCounter, SignTest(7, 5)},
		"the other says the opposite":   {metrics("tokens", sure, measuredAs(worsens, 0, 12)), notProven, result.LostToCounter, SignTest(12, 0)},
		"worse with one counter only":   {metrics("tokens", measuredAs(worsens, 0, 12), measuredAs(notProven, 6, 6)), notProven, result.LostToCounter, 1},
		"another measure is no counter": {metrics("lines", sure, measuredAs(notProven, 7, 5)), improves, "", SignTest(12, 0)},
	} {
		r := result.Result{Comparisons: []result.Comparison{{Metrics: c.metrics}}}
		Settle(&r)
		got := r.Comparisons[0].Metrics[0].Value
		if got.Verdict != c.want || got.Settled.LostTo != c.lostTo || !near(got.Settled.CorrectedP, c.p, 5e-5) {
			t.Errorf("%s: %s, %+v", name, got.Verdict, *got.Settled)
		}
	}
}

func TestSettleCorrectsForTheQuestionsOfOneCase(t *testing.T) {
	r := result.Result{}
	for _, wins := range []int{6, 12, 7, 5} {
		verdict := improves
		if wins < FewestItems {
			verdict = tooFew
		}
		r.Comparisons = append(r.Comparisons, result.Comparison{Metrics: metrics("cost", measuredAs(verdict, wins, 0))})
	}
	r.Comparisons = append(r.Comparisons, result.Comparison{Metrics: metrics("cost", result.Paired{Verdict: noData})})
	Settle(&r)
	verdicts, states := []string{}, []string{}
	for _, c := range r.Comparisons {
		verdicts, states = append(verdicts, c.Metrics[0].Value.Verdict), append(states, c.State)
	}
	if want := []string{improves, improves, improves, tooFew, noData}; !slices.Equal(verdicts, want) {
		t.Errorf("three questions: got %v want %v", verdicts, want)
	}
	if want := []string{result.SavesQualityNotMeasured, result.SavesQualityNotMeasured, result.SavesQualityNotMeasured, result.TooFew, result.NoData}; !slices.Equal(states, want) {
		t.Errorf("got %v want %v", states, want)
	}
	if first := r.Comparisons[0].Metrics[0].Value.Settled; first.Questions != 3 || first.CorrectedP != 0.0312 {
		t.Errorf("got %+v", *first)
	}
	r.Comparisons = append(r.Comparisons, result.Comparison{Metrics: metrics("cost", measuredAs(improves, 6, 0))})
	Settle(&r)
	lost := r.Comparisons[0]
	if s := lost.Metrics[0].Value; s.Verdict != notProven || s.Settled.LostTo != result.LostToQuestions || s.Settled.Alone != improves || lost.State != result.SavingNotProven {
		t.Errorf("four questions: %s, %s, %+v", lost.State, s.Verdict, *s.Settled)
	}
	r.Comparisons = r.Comparisons[:5]
	Settle(&r)
	if s := r.Comparisons[0].Metrics[0].Value; s.Verdict != improves || s.Settled.LostTo != "" {
		t.Errorf("a second time did not start from the first verdict: %s, %+v", s.Verdict, *s.Settled)
	}
}

func TestASavingAndItsQualityComeFromTheSameItems(t *testing.T) {
	build := func(checked, unchecked result.Paired) result.Result {
		c := result.Comparison{Metrics: metrics("cost", measuredAs(improves, 32, 6))}
		c.Outcomes.Set("checks", result.Quality{Verdict: result.QualityHeld})
		c.Groups.Set("small", result.Group{Metrics: metrics("cost", measuredAs(worsens, 0, 9))})
		c.Groups.Set("with checks", result.Group{Metrics: metrics("cost", checked)})
		c.Groups.Set("without checks", result.Group{Metrics: metrics("cost", unchecked)})
		return result.Result{Comparisons: []result.Comparison{c}}
	}
	for want, checked := range map[string]result.Paired{
		result.SavingNotProven:  measuredAs(notProven, 10, 8),
		result.CostsMore:        measuredAs(worsens, 2, 16),
		result.SavesQualityHeld: measuredAs(improves, 18, 0),
		result.TooFew:           measuredAs(tooFew, 4, 0),
		result.NoData:           {Verdict: noData},
	} {
		r := build(checked, measuredAs(improves, 20, 0))
		Settle(&r)
		c := r.Comparisons[0]
		if _, read, partial := Deciding(c); c.State != want || !partial || read.Verdict != checked.Verdict || c.Metrics[0].Value.Verdict != improves {
			t.Errorf("checked items say %q: state %s, want %s", checked.Verdict, c.State, want)
		}
	}
	whole := build(measuredAs(worsens, 0, 18), measuredAs(improves, 20, 0))
	whole.Comparisons[0].Groups = whole.Comparisons[0].Groups[:2]
	Settle(&whole)
	if _, _, partial := Deciding(whole.Comparisons[0]); partial || whole.Comparisons[0].State != result.SavesQualityHeld {
		t.Errorf("without a second part: state %s", whole.Comparisons[0].State)
	}
	parts := build(measuredAs(improves, 6, 0), measuredAs(improves, 20, 0))
	Settle(&parts)
	if _, read, _ := Deciding(parts.Comparisons[0]); read.Settled == nil || read.Settled.Questions != 3 || read.Verdict != improves {
		t.Errorf("the parts were not corrected: %+v", read.Settled)
	}
}

func TestSettlingTwiceChangesNothing(t *testing.T) {
	r := result.Result{Comparisons: []result.Comparison{
		{Metrics: metrics("tokens", measuredAs(improves, 6, 0), measuredAs(notProven, 4, 2))},
		{Metrics: metrics("tokens", measuredAs(improves, 6, 0), measuredAs(improves, 6, 0))},
	}}
	Settle(&r)
	raw, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	var again result.Result
	if err := json.Unmarshal(raw, &again); err != nil {
		t.Fatal(err)
	}
	Settle(&again)
	if !reflect.DeepEqual(r.Comparisons[0].Metrics, again.Comparisons[0].Metrics) || !reflect.DeepEqual(r.Comparisons[1].Metrics, again.Comparisons[1].Metrics) {
		t.Errorf("got %+v, then %+v", r.Comparisons, again.Comparisons)
	}
}

func TestChance(t *testing.T) {
	if _, asked := Chance(result.Comparison{Metrics: metrics("cost", measuredAs(tooFew, 5, 0))}); asked {
		t.Error("too few items count as a question")
	}
	p, asked := Chance(result.Comparison{Metrics: metrics("tokens", measuredAs(improves, 12, 0), measuredAs(improves, 11, 1))})
	if !asked || p != SignTest(11, 1) {
		t.Errorf("got %v, %v", p, asked)
	}
	split := result.Comparison{Metrics: metrics("cost", measuredAs(improves, 30, 0))}
	split.Outcomes.Set("checks", result.Quality{})
	split.Groups.Set("with checks", result.Group{Metrics: metrics("cost", measuredAs(notProven, 6, 4))})
	split.Groups.Set("without checks", result.Group{Metrics: metrics("cost", measuredAs(improves, 20, 0))})
	if p, asked := Chance(split); !asked || p != SignTest(6, 4) {
		t.Errorf("a split comparison: got %v, %v", p, asked)
	}
}

func TestACaseThatClaimsNoSavingHasNothingToTestOverTheBenchmark(t *testing.T) {
	r := result.Result{NoSaving: "it is a share", Comparisons: []result.Comparison{{Metrics: metrics("characters", measuredAs(improves, 12, 0))}}}
	Settle(&r)
	if got := r.Comparisons[0]; got.State != result.NoSavingClaimed || got.Metrics[0].Value.Verdict != improves {
		t.Errorf("got %s, %s", got.State, got.Metrics[0].Value.Verdict)
	}
	if _, tested := Chance(r.Comparisons[0]); tested {
		t.Error("a share is tested as if it were a saving")
	}
}

func TestMainQuestionsAreCorrectedApart(t *testing.T) {
	build := func(marked int) []result.Paired {
		var r result.Result
		for i, wins := range []int{11, 6, 5, 11, 6, 5, 6} {
			verdict := notProven
			if wins == 11 {
				verdict = improves
			}
			r.Comparisons = append(r.Comparisons, result.Comparison{Main: i < marked, Metrics: metrics("cost", measuredAs(verdict, wins, 12-wins))})
		}
		Settle(&r)
		var out []result.Paired
		for _, c := range r.Comparisons {
			out = append(out, c.Metrics[0].Value)
		}
		return out
	}
	once, apart := build(0), build(3)
	if s := once[0]; s.Verdict != improves || s.Settled.Questions != 7 || s.Settled.Second || !near(s.Settled.CorrectedP, 7*SignTest(11, 1), 5e-5) {
		t.Errorf("without main questions: %s, %+v", s.Verdict, *s.Settled)
	}
	if s := apart[0].Settled; s.Questions != 3 || s.Second || !near(s.CorrectedP, 3*SignTest(11, 1), 5e-5) {
		t.Errorf("a main question: %+v", *s)
	}
	if s := apart[3].Settled; s.Questions != 4 || !s.Second || !near(s.CorrectedP, 4*SignTest(11, 1), 5e-5) {
		t.Errorf("a second question: %+v", *s)
	}
}

func TestTheCoinRarelyCallsAnEvenSplitProven(t *testing.T) {
	for n := FewestItems; n <= 140; n++ {
		chance, ways := 0.0, 1.0
		for wins := n; 2*wins > n; wins-- {
			if SignTest(wins, n-wins) < significant {
				chance += ways / math.Pow(2, float64(n))
			}
			ways *= float64(wins) / float64(n-wins+1)
		}
		if chance > 0.025 {
			t.Errorf("%d examples: %.4f on one side", n, chance)
		}
	}
}

package choice

import (
	"slices"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
	"github.com/versatile-sh/ai-tool-bench/internal/stats"
)

var stranger = &result.Tool{Name: "stranger", Version: "1", Input: "alpha"}

func withStranger(id string, after float64) result.Result {
	r := piece(id, "read", id, 12)
	r.Arms = append(r.Arms, result.Arm{Name: "stranger", Role: "candidate", Tool: stranger})
	r.Comparisons = append(r.Comparisons, pair("stranger", "raw", 12, 100, after, result.QualityHeld), pair("stranger", "simple", 12, 90, after, result.QualityHeld))
	stats.Settle(&r)
	return r
}

func wholeJobsOf(id string, way *result.Tool, with, without int) result.Result {
	r := jobs("not proven", "not proven", result.QualityHeld)
	r.ID, r.Comparisons[0].Outcomes = id, counted(with, without, 20)
	r.Arms[2].Tool = &result.Tool{Name: way.Name, Version: way.Version}
	return r
}

func TestAWayOfOurOwnHasToBeAtLeastAsGoodAsNothingAndAsTheBestOtherTool(t *testing.T) {
	alone := func(id string, way *result.Tool) result.Result {
		r := piece(id, "read", id, 12)
		r.Arms[2].Tool = way
		return r
	}
	another := withStranger("three", 40)
	another.Function = "find"
	ours, known := wholeJobsOf("jobs", tool, 19, 19), wholeJobsOf("jobs-of-the-other", stranger, 10, 19)
	for name, one := range map[string]struct {
		results             []result.Result
		others, own, behind string
	}{
		"as good":                {[]result.Result{alone("one", tool), ours}, result.Proven, result.Proven, ""},
		"one more is wrong":      {[]result.Result{alone("one", tool), wholeJobsOf("jobs", tool, 18, 19)}, result.Proven, result.FewerRight, ""},
		"not counted":            {[]result.Result{alone("one", tool), wholeJobsOf("jobs", tool, 18, 0)}, result.Proven, result.Proven, ""},
		"the other saves more":   {[]result.Result{withStranger("one", 40), ours, known}, result.BetterSide, result.BetterSide, "stranger"},
		"the other saves less":   {[]result.Result{withStranger("one", 60), ours, known}, result.Proven, result.Proven, ""},
		"never side by side":     {[]result.Result{alone("one", tool), alone("two", stranger), ours, known}, result.Proven, result.NotBeside, "alpha"},
		"side by side elsewhere": {[]result.Result{alone("one", tool), alone("two", stranger), withStranger("three", 60), ours, known}, result.Proven, result.Proven, ""},
		"behind elsewhere":       {[]result.Result{alone("one", tool), alone("two", stranger), withStranger("three", 40), ours, known}, result.Proven, result.BetterSide, "alpha"},
		"behind at another task": {[]result.Result{withStranger("one", 60), another, ours, known}, result.Proven, result.Proven, ""},
		"the other is not on":    {[]result.Result{alone("one", tool), alone("two", stranger), ours}, result.Proven, result.Proven, ""},
	} {
		for _, own := range []bool{false, true} {
			for i := range one.results {
				for k := range one.results[i].Arms {
					arm := &one.results[i].Arms[k]
					arm.Ours = own && arm.Tool != nil && arm.Tool.Name == tool.Name
				}
			}
			want, behind := one.others, ""
			if own {
				want, behind = one.own, one.behind
			}
			got := only(t, one.results...)
			if got.Reason != want || got.Ours != own || behind != "" && got.Behind != behind || (got.State == result.On) != (want == result.Proven) {
				t.Errorf("%s, ours %v: got %s behind %q (%s), want %s behind %q", name, own, got.Reason, got.Behind, got.Why, want, behind)
			}
		}
	}
}

func TestWaitingNeverSwitchesAWayOfOurOwnOnAndChangesNoOtherReason(t *testing.T) {
	short := piece("one", "read", "one", 12)
	few := piece("one", "read", "one", 3)
	seen := map[string]bool{}
	for name, results := range map[string][]result.Result{
		"proven":           {short, wholeJobsOf("jobs", tool, 19, 19)},
		"one less right":   {short, wholeJobsOf("jobs", tool, 18, 19)},
		"no whole jobs":    {short},
		"too few examples": {few},
	} {
		choose := func(waits string) result.Choice {
			own := slices.Clone(results)
			for i := range own {
				own[i].Arms = slices.Clone(own[i].Arms)
				for k := range own[i].Arms {
					if arm := &own[i].Arms[k]; arm.Tool != nil && arm.Tool.Name == tool.Name {
						arm.Ours, arm.Waits = true, waits
					}
				}
			}
			return only(t, own...)
		}
		free := choose("")
		seen[free.State] = true
		for _, waits := range []string{result.ForARecording, result.ForAPerson} {
			held, want := choose(waits), free.Reason
			if want == result.Proven {
				want = result.Waiting
			}
			if held.State != result.Off || held.Reason != want || held.Waits != waits || held.Why == "" {
				t.Errorf("%s, waits for a %s: got %s, %s (%s), and without waiting %s, %s", name, waits, held.State, held.Reason, held.Why, free.State, free.Reason)
			}
		}
	}
	if !seen[result.On] || !seen[result.Off] {
		t.Errorf("without waiting the ways are only %v", seen)
	}
}

func TestTwoSmallerStartsOfOurOwnDoNotPushEachOtherAway(t *testing.T) {
	r := jobs("not proven", "not proven", result.QualityHeld)
	r.Arms = []result.Arm{
		{Name: "raw", Role: "baseline"},
		{Name: "gentle", Role: control, Plain: "start a", Asks: "Start with fewer tools.", Ours: true},
		{Name: "four", Role: control, Plain: "start b", Asks: "Start with four tools.", Ours: true},
	}
	r.Comparisons = nil
	for side, after := range map[string]float64{"gentle": 80, "four": 60} {
		c := jobs("not proven", "not proven", result.QualityHeld).Comparisons[0]
		c.Arm, c.Outcomes, c.Metrics = side, counted(19, 19, 20), result.Ordered[result.Paired]{{Key: dollars, Value: size(12, 100, after)}}
		r.Comparisons = append(r.Comparisons, c)
	}
	for i := range 12 {
		r.Items = append(r.Items, result.Item{ID: string(rune('a' + i))})
	}
	stats.Settle(&r)
	best, err := Make([]result.Result{r})
	if err != nil || len(best.Plain) != 2 || len(best.Choices) != 0 {
		t.Fatalf("got %+v, %v", best, err)
	}
	for _, c := range best.Plain {
		if c.State != result.On || !c.Ours || c.Right == nil || c.Right.With != 19 {
			t.Errorf("%s: got %s, %+v", c.Side, c.Reason, c.Right)
		}
	}
}

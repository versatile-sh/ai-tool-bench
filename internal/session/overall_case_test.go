package session

import (
	"math"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

func overallAs(t *testing.T, name string, price float64, wrong int) (*Plan, *Recording) {
	t.Helper()
	p := onlyTheFile(t, "../../sessions/"+name+".toml")
	rec := madeUp(t, p, p.Sizes["final"])
	for i := range rec.Sessions {
		row := &rec.Sessions[i]
		if row.Arm != "setsuzoku" {
			continue
		}
		usd := *row.CostUSD * price * (1 + 0.1*math.Sin(float64(i)))
		row.CostUSD, row.AloneUSD, row.ReportedCostUSD, row.ChargedUSD = &usd, &usd, &usd, usd
		if wrong > 0 && i%4 == 1 {
			row.Correct, row.Passed = false, false
			wrong--
		}
	}
	return p, rec
}

// Every ending is played with made-up sessions, so the case is known to be publishable whatever the recording says.
func TestTheRecordingOfEverythingCanBePublishedWhateverItSays(t *testing.T) {
	for plan, jobs := range map[string]int{"overall": 138, "overall-usual-start": 144} {
		t.Run(plan, func(t *testing.T) { everyEnding(t, plan, jobs) })
	}
}

func everyEnding(t *testing.T, plan string, jobs int) {
	t.Helper()
	for name, one := range map[string]struct {
		price   float64
		wrong   int
		verdict string
		right   string
	}{
		"cheaper and right":   {0.7, 0, "improves", "held"},
		"nothing to see":      {0.95, 0, "not proven", "held"},
		"dearer":              {1.3, 0, "worsens", "held"},
		"cheaper but wronger": {0.7, 60, "improves", "worse"},
	} {
		p, rec := overallAs(t, plan, one.price, one.wrong)
		c, out, _ := publishAs(t, p, rec, "../../sessions/"+plan+"-case.toml", "final")
		if c.Harness.Provisional != "" || c.ExpectItems != jobs || len(out.Items) != jobs || len(out.Comparisons) != 1 {
			t.Fatalf("%s: %q, %d of %d items, %d comparisons", name, c.Harness.Provisional, len(out.Items), c.ExpectItems, len(out.Comparisons))
		}
		cost, _ := out.Comparisons[0].Metrics.Get("cost in dollars")
		right, _ := out.Comparisons[0].Outcomes.Get("right")
		if cost.Verdict != one.verdict || right.Verdict != one.right {
			t.Errorf("%s: the price is %q and the right jobs are %q", name, cost.Verdict, right.Verdict)
		}
		if side := c.Arms[1]; !side.Ours || side.Waits != result.ForARecording {
			t.Errorf("%s: a single recording would switch it on: %+v", name, side)
		}
	}
}

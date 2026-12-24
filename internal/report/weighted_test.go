package report

import (
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

func TestTheWeightedNumberStandsBesideItsParts(t *testing.T) {
	attempts, price, time, all := 4.0, -20.0, -1.0, -5.0
	w := &result.Weighted{Independent: 9, AttemptsPct: &attempts, PricePct: &price, TimePct: &time, ChangePct: &all, CI95Pct: &[2]float64{-12, 3}}
	shown := func(w *result.Weighted) string {
		p := &page{}
		p.weighted(result.Result{Comparisons: []result.Comparison{{Arm: "tool", Against: "alone", Weighted: w}}})
		return p.String()
	}
	if got := shown(w); !strings.Contains(got, "| tool vs alone | +4.0% | -20.0% | -1.0% | **-5.0%** | -12.0% to +3.0% | 9 |") {
		t.Errorf("got %s", got)
	}
	if got := shown(&result.Weighted{Withheld: result.LosesQuality}); !strings.Contains(got, "| **loses quality** |") || strings.Contains(got, "%") && strings.Contains(got, "0.0%") {
		t.Errorf("got %s", got)
	}
	if got := shown(nil); got != "" {
		t.Errorf("an empty section: %s", got)
	}
}

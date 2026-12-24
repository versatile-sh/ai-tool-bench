package choice

import (
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
	"github.com/versatile-sh/ai-tool-bench/internal/stats"
)

func whole(firstPart bool, quality string) result.Result {
	kind := func(after float64) result.Group {
		return result.Group{Metrics: result.Ordered[result.Paired]{{Key: dollars, Value: size(12, 100, after)}}}
	}
	c := pair("alpha", "raw", 12, 100, 70, quality)
	c.Metrics[0].Key = dollars
	c.Metrics.Set(wholeTime, size(12, 100, 90))
	c.Groups = result.Ordered[result.Group]{{Key: "paths", Value: kind(50)}, {Key: "callers", Value: kind(99.9)}, {Key: "with quality", Value: kind(50)}}
	r := result.Result{
		ID: "map", Function: "ask", FirstPart: firstPart, Comparisons: []result.Comparison{c},
		Arms:    []result.Arm{{Name: "raw", Role: "baseline"}, {Name: "alpha", Role: "candidate", Tool: &result.Tool{Name: "alpha", Version: "1.0", SHA256: hash, NotCounted: "the map"}}},
		Harness: result.Harness{Board: "Whole jobs", Model: "claude-sonnet-5-6", Provisional: "first part, 12 of 24 pairs"},
	}
	for _, name := range []string{"paths", "callers"} {
		for i := range 12 {
			before, after := 2.0, 1.0
			if name == "callers" && i > 2 {
				after = 2
			}
			r.Items = append(r.Items, result.Item{ID: name, Group: name, Metrics: result.Ordered[result.Ordered[*float64]]{{Key: dollars, Value: result.Ordered[*float64]{{Key: "raw", Value: &before}, {Key: "alpha", Value: &after}}}}})
		}
	}
	stats.Settle(&r)
	return r
}

func TestARecordingSwitchesOnOnlyWhenItIsCompleteAndOnlyTheKindsThatWon(t *testing.T) {
	for name, one := range map[string]struct {
		firstPart      bool
		quality        string
		reason         string
		paths, callers string
	}{
		"complete":            {false, result.QualityHeld, result.Proven, result.On, result.Off},
		"first part":          {true, result.QualityNotProven, result.FirstPart, result.Off, result.Off},
		"first part, a loss":  {true, result.QualityWorse, result.NoQuality, result.Off, result.Off},
		"complete, no proof":  {false, result.QualityNotProven, result.NoQuality, result.Off, result.Off},
		"complete, with loss": {false, result.QualityWorse, result.NoQuality, result.Off, result.Off},
	} {
		t.Run(name, func(t *testing.T) {
			got := only(t, whole(one.firstPart, one.quality))
			if got.Reason != one.reason || len(got.Kinds) != 2 || got.Kinds[0].State != one.paths || got.Kinds[1].State != one.callers {
				t.Errorf("got %s (%s), kinds %+v", got.Reason, got.Why, got.Kinds)
			}
			if got.Kinds[0].Items != 12 || got.Kinds[0].Better != 12 || got.Kinds[1].Better != 3 || got.NotCounted != "the map" || got.ToolHash != hash {
				t.Errorf("got %+v", got)
			}
		})
	}
}

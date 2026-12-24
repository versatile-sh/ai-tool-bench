package session

import (
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/manifest"
)

func asked(library, job, arm, style string, run int, usd float64) Measures {
	yes := arm == "tool"
	return Measures{Library: library, Task: job, Arm: arm, RequestStyle: style, Run: run, CostUSD: &usd, Passed: &yes}
}

func TestTheEffectOfASideIsShownForEachStyle(t *testing.T) {
	rows := []Measures{}
	for i, library := range []string{"a", "b", "c", "d", "e", "f"} {
		noise := math.Exp(0.01 * float64(i%2))
		for _, job := range []string{"fix", "build"} {
			name := job + library
			rows = append(
				rows,
				asked(library, name, "alone", "short", 1, 1), asked(library, name, "tool", "short", 1, 0.5*noise),
				asked(library, name, "alone", "detailed", 2, 2), asked(library, name, "tool", "detailed", 2, 2),
				asked(library, name, "other", "short", 1, 99),
			)
		}
	}
	report := byStyle(rows, []manifest.Pair{{Arm: "tool", Against: "alone"}})
	got := report.Effects[0]
	if len(got.Styles) != 2 || got.Styles[0].Libraries != 6 || got.Styles[0].Jobs != 12 || *got.Styles[0].ChangePct != -49.7 || *got.Styles[1].ChangePct != 0 {
		t.Fatalf("%+v", got.Styles)
	}
	if got.Styles[0].Right.Passed != 12 || got.Styles[0].RightRef.Passed != 0 || got.Styles[0].RightRef.Total != 12 {
		t.Errorf("%+v, %+v", got.Styles[0].Right, got.Styles[0].RightRef)
	}
	if len(got.Gaps) != 1 || got.Gaps[0].Libraries != 6 || *got.Gaps[0].GapPct != -49.7 || got.Gaps[0].CI95Pct[1] >= 0 {
		t.Errorf("%+v", got.Gaps)
	}
	few := byStyle(rows[:10], []manifest.Pair{{Arm: "tool", Against: "alone"}}).Effects[0]
	if few.Styles[0].Jobs != 2 || few.Styles[0].Libraries != 1 || few.Styles[0].CI95Pct != nil || few.Gaps[0].CI95Pct != nil {
		t.Errorf("two jobs of one library count as %+v", few.Styles[0])
	}
	if byStyle([]Measures{{Task: "t", Arm: "tool"}}, nil) != nil {
		t.Error("jobs with a single prompt have styles")
	}
}

func TestThePublishedStylesFollowFromTheRecording(t *testing.T) {
	p := realPlan(t)
	rec := madeUp(t, p, p.Sizes["normal"])
	for i := range rec.Sessions {
		row := &rec.Sessions[i]
		row.Request = &Asked{ID: Styles[row.Run%3], Style: Styles[row.Run%3]}
	}
	_, _, dir := publish(t, p, rec)
	if err := Recount(dir); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, StylesFile), []byte("{}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if Recount(dir) == nil {
		t.Error("changed styles were not noticed")
	}
}

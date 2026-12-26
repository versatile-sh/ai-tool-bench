package audit

import (
	"fmt"
	"testing"
)

func TestAWayOfOurOwnIsAskedTwoMoreQuestions(t *testing.T) {
	sides := []armSpec{
		{Name: "raw", Role: "baseline"},
		{Name: "short", Ours: true, Tool: &toolSpec{Name: "short", Version: "1"}},
		{Name: "other", Tool: &toolSpec{Name: "other", Version: "1"}},
	}
	test := func(name string, arms []armSpec, ours, theirs float64) *auditor {
		a := &auditor{report: newReport(name), arms: arms, result: parsed(t, `{"harness": {"model": "claude-x"}}`)}
		a.spec.Function = "read a file"
		for side, change := range map[string]float64{"short": ours, "other": theirs} {
			block := parsed(t, fmt.Sprintf(`{"geomean_change_pct": %v}`, change))
			a.verdicts = append(a.verdicts, &shownVerdict{arm: side, against: "raw", block: block})
		}
		return a
	}
	for name, one := range map[string]struct {
		own, theirs, both bool
		change            float64
		task              string
		reason, behind    string
	}{
		"of somebody else":  {theirs: true, reason: "proven"},
		"alone":             {own: true, reason: "proven"},
		"never beside":      {own: true, theirs: true, reason: "ours-not-beside", behind: "other"},
		"beside and behind": {own: true, theirs: true, both: true, change: -30, reason: "better-side", behind: "other"},
		"behind elsewhere":  {own: true, theirs: true, both: true, change: -30, task: "find", reason: "ours-not-beside", behind: "other"},
		"beside and equal":  {own: true, theirs: true, both: true, change: -40, reason: "proven"},
	} {
		first, second := test("first", sides[:2], -50, 0), test("second", []armSpec{sides[0], sides[2]}, 0, -40)
		all := []*auditor{first, second}
		if one.both {
			both := test("both", sides, one.change, -40)
			if one.task != "" {
				both.spec.Function = one.task
			}
			all = append(all, both)
		}
		short, other := &candidate{audited: first, all: all, arm: sides[1], reference: "raw", reason: "proven"}, &candidate{audited: second, all: all, arm: sides[2], reference: "raw", reason: "luck"}
		short.arm.Ours = one.own
		if one.theirs {
			other.reason = "proven"
		}
		if reason := short.besidesAll(all, []*candidate{short, other}); one.own && reason != one.reason && !(reason == "" && one.reason == "proven") || short.behind != one.behind && one.own {
			t.Errorf("%s: got %q behind %q, want %q behind %q", name, reason, short.behind, one.reason, one.behind)
		}
	}
}

func TestAWayOfOurOwnThatWaitsIsNeverProven(t *testing.T) {
	for _, one := range []struct {
		arm           armSpec
		before, after string
	}{
		{armSpec{Ours: true}, "proven", "proven"},
		{armSpec{Ours: true, Waits: "person"}, "proven", "ours-waits"},
		{armSpec{Ours: true, Waits: "second recording"}, "proven", "ours-waits"},
		{armSpec{Ours: true, Waits: "person"}, "ours-fewer-right", "ours-fewer-right"},
		{armSpec{Ours: true, Waits: "person"}, "luck", "luck"},
	} {
		if got := one.arm.held(one.before); got != one.after {
			t.Errorf("%+v: got %q", one, got)
		}
	}
}

func TestOneRightJobLessKeepsAWayOfOurOwnBack(t *testing.T) {
	for less, wanted := range map[float64]bool{0: true, 1: false} {
		if got := asOftenRight(tally{passed: 19 - less, total: 20}, tally{passed: 19, total: 20}); got != wanted {
			t.Errorf("%v less: got %v", less, got)
		}
	}
	if asOftenRight(tally{}, tally{}) || asOftenRight(tally{passed: 19, total: 19}, tally{passed: 19, total: 20}) {
		t.Error("jobs that nobody counted on both sides are enough")
	}
}

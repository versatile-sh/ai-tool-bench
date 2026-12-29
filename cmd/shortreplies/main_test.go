package main

import (
	"fmt"
	"strings"
	"testing"
)

const tool = "caveman"

type invented struct{ price, right, untrue float64 }

func recorded(sides map[string]invented) []row {
	rows := []row{}
	for i := range 72 {
		runs, service := 2, i >= 60
		if service {
			runs = 6
		}
		for run := range runs {
			for _, arm := range []string{plain, tool, ours} {
				is, n := sides[arm], float64((i*7+run*3)%20)/20
				one := row{Task: fmt.Sprint("job-", i), Library: fmt.Sprint("code-", i/4), Arm: arm, Run: run + 1, Passed: n < is.right, CostUSD: new(is.price * (1 + n/10))}
				if one.NothingFalse = new(n >= is.untrue); service {
					one.Library, one.Passed, one.NothingFalse, one.WorkingPct = "", false, nil, new(100.0)
				}
				rows = append(rows, one)
			}
		}
	}
	return rows
}

func TestAllFourRulesAreAskedOverBothParts(t *testing.T) {
	good := invented{0.15, 0.8, 0.1}
	for name, one := range map[string]struct {
		ours, tool invented
		want       [4]bool
	}{
		"cheaper and as good":           {invented{0.13, 0.8, 0.1}, good, [4]bool{true, true, true, true}},
		"cheaper and one in twenty off": {invented{0.13, 0.75, 0.1}, good, [4]bool{false, true, true, true}},
		"the same as nothing":           {good, good, [4]bool{true, false, true, true}},
		"dearer than the tool":          {invented{0.13, 0.8, 0.1}, invented{0.12, 0.8, 0.1}, [4]bool{true, true, false, true}},
		"more false statements":         {invented{0.13, 0.8, 0.15}, good, [4]bool{true, true, true, false}},
	} {
		d, err := decide(recorded(map[string]invented{plain: good, tool: one.tool, ours: one.ours}))
		if err != nil || d.Holds() != one.want {
			t.Errorf("%s: %v, %v", name, d.Holds(), err)
		}
	}
}

func TestOnlyACompleteRecordingDecides(t *testing.T) {
	same := invented{0.15, 0.8, 0.1}
	rows := recorded(map[string]invented{plain: same, tool: same, ours: same})
	broken := append([]row{}, rows...)
	broken[2].CheckBroken = true
	for name, one := range map[string][]row{
		"one session is missing": rows[:len(rows)-1],
		"one stands there twice": append(rows[:len(rows)-1:len(rows)-1], rows[0]),
		"one has no verdict":     broken,
	} {
		if _, err := decide(one); err == nil {
			t.Errorf("%s: it was decided", name)
		}
	}
	var out strings.Builder
	d, err := decide(rows)
	if err != nil {
		t.Fatal(err)
	}
	if d.write(&out); strings.Count(out.String(), "\n") != 6 {
		t.Error(out.String())
	}
}

func TestCavemanGetsAVerdictOfItsOwnThatChangesNoRule(t *testing.T) {
	good := invented{0.15, 0.8, 0.1}
	for want, price := range map[string]float64{"dearer, proven": 0.17, "cheaper, proven": 0.13, "not proven": 0.15} {
		d, err := decide(recorded(map[string]invented{plain: good, tool: {price, 0.8, 0.1}, ours: {0.12, 0.8, 0.1}}))
		if err != nil || d.priceAlone() != want || d.Holds() != [4]bool{true, true, true, true} {
			t.Errorf("$%.2f gives %q and %v, %v; want %q", price, d.priceAlone(), d.Holds(), err, want)
		}
	}
	narrow, err := decide(recorded(map[string]invented{plain: good, tool: good, ours: good}))
	if err != nil {
		t.Fatal(err)
	}
	narrow.Alone.Verdict, narrow.Alone.SignTestP = "worsens", 0.0251
	if says := narrow.priceAlone(); says != "not proven" {
		t.Errorf("a coin test above the limit gives %q", says)
	}
}

package audit

import "testing"

func TestAnAddOnThatAsksSomethingIsAQuestionWithoutAFunction(t *testing.T) {
	small := armSpec{Name: "small", Role: "candidate", Asks: "Change little.", Tool: &toolSpec{Name: "small", Version: "1"}}
	short := armSpec{Name: "short", Role: "candidate", Asks: "Answer briefly.", Tool: &toolSpec{Name: "short", Version: "1"}}
	silent := armSpec{Name: "silent", Role: "candidate", Tool: &toolSpec{Name: "silent", Version: "1"}}
	a := &auditor{report: newReport("jobs"), arms: []armSpec{{Name: "raw", Role: "baseline"}, {Name: "does-nothing", Role: "control"}, small, short, silent}}
	for _, name := range []string{"small", "short"} {
		a.verdicts = append(a.verdicts, &shownVerdict{arm: name, against: "raw", state: "saving-not-proven"})
	}
	a.result = parsed(t, `{"first_part": false}`)
	all := candidates([]*auditor{a})
	if len(all) != 2 || all[0].arm.Name != "small" || all[1].arm.Name != "short" {
		t.Fatalf("got %d lines", len(all))
	}
	for _, c := range all {
		c.decide(nil, all)
		if c.reason != "no-saving" || len(c.simpleWays()) != 0 {
			t.Errorf("%s: got %s, %q", c.arm.Name, c.reason, c.simpleWays())
		}
	}
	if small.is(short) {
		t.Error("one add-on counts as the other one")
	}
}

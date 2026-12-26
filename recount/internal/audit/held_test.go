package audit

import "testing"

func TestAToolIsOnOnlyWhenEveryRecordingOfWholeJobsStaysAsGood(t *testing.T) {
	recorded := func(id, word string, firstPart bool) *auditor {
		text := cheaperJob
		if firstPart {
			text = `{"first_part": true, ` + text[1:]
		}
		result := parsed(t, text)
		arm := armSpec{Name: "short", Tool: &toolSpec{Name: "alpha", Version: "1"}}
		return &auditor{report: newReport(id), arms: []armSpec{{Name: "raw", Role: "baseline"}, arm}, result: result, verdicts: []*shownVerdict{
			{entry: result.at("comparisons").list()[0], arm: "short", against: "raw", checks: []check{{name: "safe", word: notAsked}, {name: "right", word: word}}},
		}}
	}
	for name, one := range map[string]struct {
		jobs          []*auditor
		reason, check string
		in            string
	}{
		"held":                       {[]*auditor{recorded("jobs", held, false)}, "proven", "", "jobs"},
		"better":                     {[]*auditor{recorded("jobs", better, false)}, "proven", "", "jobs"},
		"not proven":                 {[]*auditor{recorded("jobs", notProven, false)}, "not-held-in-whole-jobs", "right", "jobs"},
		"worse":                      {[]*auditor{recorded("jobs", worse, false)}, "loses-in-whole-jobs", "right", "jobs"},
		"only one of two recordings": {[]*auditor{recorded("more", notProven, false), recorded("jobs", held, false)}, "not-held-in-whole-jobs", "right", "more"},
		"a first part says nothing":  {[]*auditor{recorded("jobs", notProven, true)}, "candidate", "", ""},
	} {
		arm := armSpec{Name: "short", Tool: &toolSpec{Name: "alpha", Version: "1"}}
		shown := &shownVerdict{entry: parsed(t, lostText), arm: "short", against: "raw", state: "saves-quality-held", solid: true, checks: []check{{name: information, word: held}}}
		single := &auditor{spec: caseFile{Function: "read a page"}, report: newReport("page"), arms: []armSpec{{Name: "raw", Role: "baseline"}, arm}, verdicts: []*shownVerdict{shown}}
		c := &candidate{audited: single, arm: arm, reference: "raw", corrected: 0.001}
		c.decide(append([]*auditor{single}, one.jobs...), []*candidate{c})
		if c.reason != one.reason || c.check != one.check || c.jobs != one.in {
			t.Errorf("%s: got %s, %q in %q", name, c.reason, c.check, c.jobs)
		}
	}
}

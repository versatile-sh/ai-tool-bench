package audit

import (
	"strings"
	"testing"
)

func TestAPastedTextNamesTheRecordingInWhichSomebodyPastedIt(t *testing.T) {
	nameless := strings.Replace(lostText, `"facts_kept": 1550`, `"facts_kept": 1549`, 1)
	for reason, page := range map[string]struct{ text, word string }{
		"proven":     {lostText, held},
		"named-loss": {lostText, worse},
		"no-quality": {nameless, worse},
	} {
		arm := armSpec{Name: "short", Tool: &toolSpec{Name: "alpha", Version: "1"}}
		sides := []armSpec{{Name: "raw", Role: "baseline"}, arm}
		pasted := arm
		pasted.Pasted = "page/short"
		single := &auditor{spec: caseFile{Function: "read a page"}, report: newReport("page"), arms: sides, verdicts: []*shownVerdict{
			{entry: parsed(t, page.text), arm: "short", against: "raw", state: "saves-quality-lost", solid: true, checks: []check{{name: information, word: page.word}}},
		}}
		jobs := func(id string, sides []armSpec) *auditor {
			result := parsed(t, cheaperJob)
			return &auditor{report: newReport(id), arms: sides, result: result, verdicts: []*shownVerdict{
				{entry: result.at("comparisons").list()[0], arm: "short", against: "raw", state: "saves-quality-held", solid: true, checks: []check{{name: "right", word: held}}},
			}}
		}
		handed, later := jobs("handed", []armSpec{sides[0], pasted}), jobs("later", sides)
		all := []*auditor{single, handed, later}
		c := &candidate{audited: handed, all: all, arm: pasted, reference: "raw"}
		c.decide(all, []*candidate{c})
		if c.reason != reason || c.jobs != "handed" {
			t.Errorf("%s: got %s with %q", reason, c.reason, c.jobs)
		}
	}
}

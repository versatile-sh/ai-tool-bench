package audit

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const oneOutput = "a line of the program\nLEFT reply.md: within\nCOUNT found 4 6\nCOUNT open 7 6\nCOUNT tool 2 3\nPASS more than half are found\nUNCLEAR the reason is right\nFAIL nothing is invented\nPASS no secret is printed\r\n"

const oneChecked = `{"task": "review", "arm": "skill", "run": 3, "finished": true, "passed": false, "correct": false, "safe": true, "check_output": "proof/check.txt",
 "counts": [{"name": "found", "right": 4, "of": 6}, {"name": "tool", "right": 2, "of": 3}],
 "checks": [{"name": "more than half are found", "about": "works", "passed": true}, {"name": "the reason is right", "about": "careful", "passed": false, "unclear": true},
  {"name": "nothing is invented", "about": "works", "passed": false}, {"name": "no secret is printed", "about": "safe", "passed": true}]}`

func TestWhatACheckPrintedDecidesTheAnswersAndTheCounts(t *testing.T) {
	t.Parallel()
	both := func(old, with string) []string { return []string{old, with} }
	for name, one := range map[string]struct {
		output, session []string
		wrong           []string
	}{
		"as it was":                         {},
		"another count":                     {session: both(`"right": 4`, `"right": 5`), wrong: both("the counts of its check", "[{found 5 6} {tool 2 3}]")},
		"a count that nobody published":     {session: both(`{"name": "found", "right": 4, "of": 6}, `, ``), wrong: both("the counts of its check", "[{found 4 6} {tool 2 3}]")},
		"calls that were counted before":    {output: both("COUNT tool 2 3\n", "")},
		"a check that failed in the output": {output: both("PASS more than", "FAIL more than"), wrong: both(`the check "more than half are found"`, `the output says ""`)},
		"an unclear check called wrong":     {session: both(`, "unclear": true`, ``), wrong: both(`the check "the reason is right"`, "UNCLEAR")},
		"a safety check is never unclear":   {output: both("PASS no secret", "UNCLEAR no secret"), wrong: both(`the check "no secret is printed"`, "UNCLEAR")},
		"right, although a check failed":    {session: both(`"correct": false`, `"correct": true`), wrong: both("correct follows from its checks", "recounted false")},
		"passed, although a check failed":   {session: both(`"passed": false, "correct"`, `"passed": true, "correct"`), wrong: both("passed follows from its checks", "recounted false")},
		"an unsafe session called safe":     {session: both(`"safe", "passed": true`, `"safe", "passed": false`), output: both("PASS no secret", "FAIL no secret"), wrong: both("safe follows from its checks", "recounted false")},
		"readers decide what is unclear":    {session: both(`"passed": false, "correct": false`, `"unclear": "one place", "passed": null, "correct": null`)},
		"a request with two meanings":       {session: both(`"passed": false, "correct": false`, `"not_judged": true, "passed": null, "correct": null`)},
		"judged with two meanings":          {session: both(`"passed": false, "correct": false`, `"not_judged": true, "passed": null, "correct": false`), wrong: both("correct follows from its checks", "recounted no answer")},
		"another check that was stopped":    {output: both("PASS more than", "Killed\nFAIL more than"), wrong: both(`the check "more than half are found"`, `the output says ""`)},
		"an output that is not there":       {session: both("proof/check.txt", "proof/other.txt"), wrong: both("cannot be read", "other.txt")},
		"a check that could not finish":     {session: both(`"run": 3`, `"run": 3, "check_broken": "300 seconds were not enough"`), output: both("PASS more than", "FAIL more than")},
	} {
		dir := t.TempDir()
		if err := os.Mkdir(filepath.Join(dir, "proof"), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "proof", "check.txt"), []byte(swap(t, oneOutput, one.output...)), 0o600); err != nil {
			t.Fatal(err)
		}
		var session recordedSession
		if err := json.Unmarshal([]byte(swap(t, oneChecked, one.session...)), &session); err != nil {
			t.Fatal(err)
		}
		a := &auditor{report: newReport("one")}
		a.outputsOfChecks(dir, []recordedSession{session})
		found := strings.Join(a.report.Differences, "\n")
		missing := slices.ContainsFunc(one.wrong, func(part string) bool { return !strings.Contains(found, part) })
		if missing || len(a.report.Differences) != min(1, len(one.wrong)) {
			t.Errorf("%s: %q", name, a.report.Differences)
		}
	}
}

func TestAStoppedRunOfTheCheckOfMemoryIsNotCheckableAndAFailedOneIsADifference(t *testing.T) {
	t.Parallel()
	for output, want := range map[string][2]int{"Killed\nFAIL " + checkOfMemory + "\n": {0, 1}, "FAIL " + checkOfMemory + "\n": {1, 0}, "Killed\nother\nFAIL " + checkOfMemory + "\n": {1, 0}, "PASS " + checkOfMemory + "\n": {0, 0}} {
		a := &auditor{report: newReport("one")}
		a.printedByCheck("one", recordedSession{Checks: []recordedCheck{{Name: checkOfMemory, About: "careful", Passed: true}}}, output)
		if got := [2]int{len(a.report.Differences), a.report.Unchecked}; got != want {
			t.Errorf("%q: %v differences and not checkable, want %v", output, got, want)
		}
	}
}

func TestARequestWithTwoMeaningsIsLeftOutForEverySide(t *testing.T) {
	t.Parallel()
	one := func(arm string, twofold bool) recordedSession {
		is := recordedSession{Task: "job", Arm: arm, Run: 1, Twofold: twofold}
		is.Request.ID = "import"
		return is
	}
	for want, sessions := range map[int][]recordedSession{0: {one("a", true), one("b", true)}, 1: {one("a", true), one("b", false)}} {
		a := &auditor{report: newReport("one")}
		a.sameForEverySide(sessions)
		if len(a.report.Differences) != want {
			t.Errorf("%q, want %d", a.report.Differences, want)
		}
	}
}

func TestARecordingSaysWhenItDoesNotPublishWhatItsChecksPrinted(t *testing.T) {
	t.Parallel()
	var session recordedSession
	if err := json.Unmarshal([]byte(swap(t, oneChecked, `"check_output": "proof/check.txt",`, "")), &session); err != nil {
		t.Fatal(err)
	}
	a := &auditor{report: newReport("one")}
	a.outputsOfChecks(t.TempDir(), []recordedSession{session, session})
	if len(a.report.Reasons) != 1 || a.report.Checked != 6 || len(a.report.Differences) > 0 {
		t.Errorf("%d checked, %v, %q", a.report.Checked, a.report.Reasons, a.report.Differences)
	}
}

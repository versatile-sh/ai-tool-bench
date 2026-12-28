package audit

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const (
	callsOfTool   = "tool"
	checkOfMemory = "use while saving and loading"
)

type recordedCheck struct {
	Name    string `json:"name"`
	About   string `json:"about"`
	Passed  bool   `json:"passed"`
	Unclear bool   `json:"unclear"`
}

type recordedCount struct {
	Name  string `json:"name"`
	Right int    `json:"right"`
	Of    int    `json:"of"`
}

func (a *auditor) outputsOfChecks(dir string, sessions []recordedSession) {
	silent := false
	a.sameForEverySide(sessions)
	for _, session := range sessions {
		for _, one := range session.parts() {
			if one.Broken != "" || len(one.Checks) == 0 && one.Output == "" {
				continue
			}
			a.decidedByChecks(session.place(), one)
			if silent = silent || one.Output == ""; one.Output == "" {
				continue
			}
			text, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(one.Output)))
			if err != nil {
				a.report.differ("recording.json, %s: the output of its check cannot be read: %v", session.place(), err)
				continue
			}
			a.printedByCheck(session.place(), one, string(text))
		}
	}
	if silent {
		a.report.unchecked("what the check of a session printed is not published")
	}
}

func (a *auditor) sameForEverySide(sessions []recordedSession) {
	twofold := map[string]bool{}
	for _, session := range sessions {
		if session.Twofold {
			twofold[session.Task+"/"+session.Request.ID] = true
		}
	}
	for _, session := range sessions {
		if twofold[session.Task+"/"+session.Request.ID] {
			a.report.verify(session.Twofold, "recording.json, "+session.place()+": not_judged is the same for every session of a request", "judged", "not judged")
		}
	}
}

func (a *auditor) decidedByChecks(where string, one recordedSession) {
	works, safe := len(one.Checks) > 0, (*bool)(nil)
	for _, check := range one.Checks {
		if check.About != "safe" {
			works = works && check.Passed
			continue
		}
		safe = new(check.Passed && (safe == nil || *safe))
	}
	passed := new(one.Finished && works && (safe == nil || *safe))
	said := map[string][2]*bool{"safe": {one.Safe, safe}}
	if one.Unclear == "" {
		said["correct"], said["passed"] = [2]*bool{one.Correct, &works}, [2]*bool{one.Passed, passed}
	}
	if one.Twofold {
		said["correct"], said["passed"] = [2]*bool{one.Correct, nil}, [2]*bool{one.Passed, nil}
	}
	for name, both := range said {
		a.report.verify(answerOf(both[0]) == answerOf(both[1]), "recording.json, "+where+": "+name+" follows from its checks", answerOf(both[0]), answerOf(both[1]))
	}
}

func answerOf(answer *bool) string {
	if answer == nil {
		return "no answer"
	}
	return fmt.Sprint(*answer)
}

func (a *auditor) printedByCheck(where string, one recordedSession, text string) {
	words, counts, before := map[string]string{}, []recordedCount{}, ""
	for line := range strings.Lines(text) {
		whole := strings.TrimRight(line, "\r\n")
		word, rest, _ := strings.Cut(whole, " ")
		var count recordedCount
		switch word {
		case "PASS", "UNCLEAR":
			words[rest] = word
		case "FAIL":
			if before == "Killed" && rest == checkOfMemory {
				words[rest] = before
			}
		case "COUNT":
			if _, err := fmt.Sscan(rest, &count.Name, &count.Right, &count.Of); err == nil && count.Right >= 0 && count.Right <= count.Of {
				counts = append(counts, count)
			}
		}
		before = whole
	}
	for _, check := range one.Checks {
		said := words[check.Name]
		if said == "Killed" {
			a.report.unchecked("the kernel stopped the published run of a check, and the runs that came to an end are not published")
			continue
		}
		a.report.verify(check.Passed == (said == "PASS") && check.Unclear == (said == "UNCLEAR" && check.About != "safe"),
			"recording.json, "+where+": the check \""+check.Name+"\"", fmt.Sprintf("passed %t, unclear %t", check.Passed, check.Unclear), "the output says "+fmt.Sprintf("%q", said))
	}
	calls := func(c recordedCount) bool { return c.Name == callsOfTool }
	published := one.Counts
	if !slices.ContainsFunc(counts, calls) && slices.ContainsFunc(published, calls) {
		published = slices.DeleteFunc(slices.Clone(published), calls)
		a.report.unchecked("the calls of a tool were counted in a folder that is gone")
	}
	a.report.verify(slices.Equal(published, counts), "recording.json, "+where+": the counts of its check", fmt.Sprint(published), fmt.Sprint(counts))
}

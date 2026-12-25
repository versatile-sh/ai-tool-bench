package docs

import (
	"strconv"
	"strings"
	"testing"
)

const lookAtTdd = "sessions/skills/tdd-look.json"

func TestTheLookAtTddPlantedItsMistakesInRecordedCode(t *testing.T) {
	var look struct {
		Sessions, Tried, Counted, Noticed int
		OldTestsNotice                    int `json:"old_tests_notice"`
		Mistakes                          []struct {
			Change, File, Before, After, Result string
			Line                                int
			HiddenChecks                        []string `json:"hidden_checks"`
			OldTestsNotice                      bool     `json:"old_tests_notice"`
		}
	}
	load(t, lookAtTdd, &look)
	changes, results, old := map[string]map[string]string{}, map[string]int{}, 0
	for _, m := range look.Mistakes {
		if changes[m.Change] == nil {
			changes[m.Change] = addedLines(text(t, m.Change))
		}
		place := m.File + ":" + strconv.Itoa(m.Line)
		if is, found := changes[m.Change][place]; !found || strings.TrimSpace(is) != m.Before || m.After == m.Before {
			t.Errorf("%s: line %s is %q, and the mistake replaces %q by %q", m.Change, place, is, m.Before, m.After)
		}
		if counts := m.Result == "noticed" || m.Result == "not noticed"; counts != (len(m.HiddenChecks) > 0) {
			t.Errorf("%s: %s is called %q, and %d hidden checks fail", m.Change, place, m.Result, len(m.HiddenChecks))
		}
		if results[m.Result]++; m.OldTestsNotice {
			old++
		}
	}
	counted := results["noticed"] + results["not noticed"]
	is := [...]int{len(changes), len(look.Mistakes), counted, results["noticed"], old}
	if says := [...]int{look.Sessions, look.Tried, look.Counted, look.Noticed, look.OldTestsNotice}; is != says {
		t.Errorf("the mistakes give %v, and the head of the file says %v", is, says)
	}
}

func addedLines(change string) map[string]string {
	out, file, line := map[string]string{}, "", 0
	for row := range strings.SplitSeq(change, "\n") {
		name, starts := strings.CutPrefix(row, "+++ b/")
		switch {
		case strings.HasPrefix(row, "diff --git "):
			file = ""
		case starts && file == "":
			file = name
		case strings.HasPrefix(row, "@@ "):
			_, at, _ := strings.Cut(row, " +")
			line, _ = strconv.Atoi(at[:strings.IndexAny(at, ", ")])
		case strings.HasPrefix(row, "+") && file != "":
			out[file+":"+strconv.Itoa(line)] = row[1:]
			line++
		case strings.HasPrefix(row, " "):
			line++
		}
	}
	return out
}

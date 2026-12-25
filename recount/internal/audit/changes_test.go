package audit

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const readChange = `{"truths": {"fix": {"file": "sessions/readings/passed/fix.md", "guide": {"file": "sessions/readings/PASSED.md", "sha256": "0"}}}, "answers": [{"id": "50a30af5783c04da", "task": "fix", "right": true, "also_false": false, "readings": [
 {"reader": "first", "right": true, "also_false": false}, {"reader": "second", "right": true, "also_false": false}]}]}`

func auditChange(t *testing.T, change, recording, row, readings string) *Report {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "cases", "one")
	if change != "" {
		folder := filepath.Join(dir, "proof", "fix", "tool", "2.1")
		if err := os.MkdirAll(folder, 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(folder, "changes.diff"), []byte(change), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return auditFolder(t, dir, recording, row, readings)
}

func TestAChangeNeedsTheCheckAndTheReaders(t *testing.T) {
	const twice = "+ twice\n"
	read := swap(t, oneRecording, `"run": 2, "same_time": true`, `"run": 2, "attempt": 1, "read_as": "50a30af5783c04da", "same_time": true`)
	row := func(alone, passed, correct string) string {
		return swap(t, oneRow, `"passed": true, "correct": true`, `"passes_check": `+alone+`, "passed": `+passed+`, "correct": `+correct)
	}
	refused := strings.ReplaceAll(readChange, `"right": true`, `"right": false`)
	failed := swap(t, read, `"passed": true, "correct": true, "checks"`, `"passed": false, "correct": false, "checks"`)
	unread := swap(t, readChange, `"id": "50a30af5783c04da"`, `"id": "another"`)
	yes, no, open := row("true", "true", "true"), row("false", "false", "false"), row("null", "null", "null")

	differs(t, "both say yes", auditChange(t, twice, read, yes, readChange))
	differs(t, "the readers refuse it", auditChange(t, twice, read, row("true", "false", "false"), refused))
	differs(t, "the readers refuse it, and the row does not say so", auditChange(t, twice, read, yes, refused), "passed", "correct")
	differs(t, "the check refuses it", auditChange(t, twice, failed, no, readChange))
	differs(t, "the check refuses it, and the row follows the readers", auditChange(t, twice, failed, row("false", "true", "true"), readChange), "passed", "correct")
	differs(t, "nobody learns what the check said", auditChange(t, twice, read, oneRow, readChange), "passes_check")
	differs(t, "it passed and nobody has read it", auditChange(t, twice, read, yes, unread), "has no change of fix tool run 2")
	differs(t, "the check refuses it, so nobody has to read it", auditChange(t, twice, failed, no, unread))

	unsafe := swap(t, read, `"passed": true, "correct": true, "checks"`, `"passed": false, "correct": true, "safe": false, "checks"`)
	differs(t, "it is right and not safe", auditChange(t, twice, unsafe, row("false", "false", "true"), readChange))
	differs(t, "nobody has read what is right and not safe", auditChange(t, twice, unsafe, row("false", "false", "true"), unread), "has no change of fix tool run 2")
	differs(t, "the session never ended", auditChange(t, twice, swap(t, read, `"finished": true`, `"finished": false`), no, readChange))
	broken := swap(t, read, `"passed": true, "correct": true, "checks"`, `"passed": null, "correct": null, "check_broken": "too slow", "checks"`)
	differs(t, "the check broke", auditChange(t, twice, broken, open, readChange))
	differs(t, "the check broke, and the row follows the readers", auditChange(t, twice, broken, yes, readChange), "passes_check", "passed", "correct")
}

func TestTheReadersGotThePublishedChange(t *testing.T) {
	const twice = "+ twice\n"
	named := swap(t, oneRecording, `"run": 2, "same_time": true`, `"run": 2, "attempt": 1, "read_as": "50a30af5783c04da", "same_time": true`)
	nameless := swap(t, named, `"read_as": "50a30af5783c04da", `, ``)
	refused := func(recording string) string {
		return swap(t, recording, `"passed": true, "correct": true, "checks"`, `"passed": false, "correct": false, "checks"`)
	}
	row := swap(t, oneRow, `"passed": true, "correct": true`, `"passes_check": false, "passed": false, "correct": false`)
	for name, c := range map[string]struct {
		change, recording string
		unchecked         int
		want              []string
	}{
		"the published change":                {twice, named, 0, nil},
		"another change":                      {"+ once\n", named, 0, []string{"read_as"}},
		"a change without its name":           {twice, nameless, 0, []string{"read_as"}},
		"no change and no name":               {"", nameless, 0, nil},
		"a name without a change":             {"", named, 0, []string{"read_as"}},
		"nothing changed, and it has a name":  {"", swap(t, named, `"finished": true`, `"changed_nothing": true, "work_withheld": "x", "finished": true`), 0, []string{"read_as"}},
		"a withheld change":                   {"", swap(t, named, `"finished": true`, `"work_withheld": "x", "finished": true`), 1, nil},
		"a withheld change without its name":  {"", swap(t, nameless, `"finished": true`, `"work_withheld": "x", "finished": true`), 0, []string{"because the change is withheld"}},
		"only the output is withheld":         {twice, swap(t, named, `"finished": true`, `"work_withheld": "x", "finished": true`), 0, nil},
		"a change without its new folders":    {"Left out: 9 new files in new/\n", named, 1, nil},
		"the same, and it has no name either": {"Left out: 9 new files in new/\n", nameless, 0, []string{"read_as"}},
		"a session that is not compared": {
			twice, swap(t, named, `{"task": "left out", "arm": "tool", "run": 1, "same_time": false}`, `{"task": "fix", "arm": "tool", "run": 1, "attempt": 3, "read_as": "0123456789abcdef", "same_time": false}`),
			0, []string{"fix tool 1.3: read_as"},
		},
		"a job whose changes nobody reads": {
			twice, swap(t, named, `"run": 1, "same_time": false`, `"run": 1, "read_as": "0123456789abcdef", "same_time": false`), 0, []string{"nobody reads the changes of this job"},
		},
	} {
		report := auditChange(t, c.change, refused(c.recording), row, readChange)
		if differs(t, name, report, c.want...); report.Unchecked != c.unchecked {
			t.Errorf("%s: %d values were not checked", name, report.Unchecked)
		}
	}
	differs(t, "the word of the check in a row of a free answer", auditRecording(t, oneRecording, swap(t, oneRow, `"passed": true`, `"passes_check": true, "passed": true`), ""), "passes_check")
}

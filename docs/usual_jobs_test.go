package docs

import (
	"fmt"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/session"
)

var (
	fileWithTests = regexp.MustCompile(`(^|/)tests?/|_test\.go$|\.te?st[.-]`)
	changedLines  = regexp.MustCompile(`^@@ -\d+(?:,(\d+))? \+\d+(?:,(\d+))? @@`)
	asksForATest  = regexp.MustCompile(`(?i)\btests?\b`)
)

func hasNewTest(change string) bool {
	more, inTests := 0, false
	for line := range strings.Lines(change) {
		if _, file, ok := strings.Cut(line, " b/"); ok && strings.HasPrefix(line, "diff --git ") {
			inTests = fileWithTests.MatchString(strings.TrimSpace(file))
		}
		if is := changedLines.FindStringSubmatch(line); is != nil && inTests {
			more += linesOf(is[2]) - linesOf(is[1])
		}
	}
	return more > 0
}

func linesOf(hunk string) int {
	n, err := strconv.Atoi(hunk)
	if err != nil {
		return 1
	}
	return n
}

type writtenTests struct {
	jobs, withheld, asked int
	ofSide, whenAsked     map[string]int
}

func testsOfTheSides(t *testing.T) writtenTests {
	t.Helper()
	var rec session.Recording
	load(t, "cases/"+usualJobs+"/"+session.RecordingFile, &rec)
	type job struct {
		asked, withheld bool
		tested          []string
	}
	jobs := map[string]*job{}
	for _, row := range rec.Comparable() {
		if row.Group != "fix" && row.Group != "build" {
			continue
		}
		name := fmt.Sprint(row.Task, " ", row.Run)
		if jobs[name] == nil {
			task, _ := rec.Tasks.Get(row.Task)
			jobs[name] = &job{asked: slices.ContainsFunc(task.Requests, func(one session.Wording) bool {
				return row.Request != nil && one.ID == row.Request.ID && asksForATest.MatchString(one.Text)
			})}
		}
		if row.WorkWithheld != "" {
			jobs[name].withheld = true
		}
		if row.Diff != "" && hasNewTest(text(t, path.Join("cases", usualJobs, row.Diff))) {
			jobs[name].tested = append(jobs[name].tested, row.Arm)
		}
	}
	all := writtenTests{ofSide: map[string]int{}, whenAsked: map[string]int{}}
	for _, one := range jobs {
		if one.withheld {
			all.withheld++
			continue
		}
		all.jobs++
		if one.asked {
			all.asked++
		}
		for _, side := range one.tested {
			all.ofSide[side]++
			if one.asked {
				all.whenAsked[side]++
			}
		}
	}
	return all
}

func newTests(tick string) func(*testing.T) string {
	return func(t *testing.T) string {
		t.Helper()
		all := testsOfTheSides(t)
		for side := range all.ofSide {
			if all.whenAsked[side] != all.asked {
				t.Errorf("%s has a new test in %d of the %d jobs whose request asks for one, and the pages say in all", side, all.whenAsked[side], all.asked)
			}
		}
		named := func(tool string) string { return fmt.Sprintf("%d with %s%s%s", all.ofSide[tool], tick, tool, tick) }
		return fmt.Sprintf("of %d jobs that change code, %d got a new test without a tool, %d with the add-on that does nothing, %s, %s, %s and %d with one sentence in the instructions. In the %d jobs whose request asks for a test, every side wrote one",
			all.jobs, all.ofSide["no-tool"], all.ofSide["does-nothing"], named("rtk"), named("caveman"), named("ponytail"), all.ofSide["one-sentence"], all.asked)
	}
}

func theCaseSays(t *testing.T, words string) {
	t.Helper()
	for _, file := range []string{"sessions/case.toml", "cases/agent-sessions/case.toml", "results/agent-sessions.json", "results/agent-sessions.md"} {
		if !strings.Contains(text(t, file), words) {
			t.Errorf("%s does not say %q", file, words)
		}
	}
}

func TestTheCaseSaysHowManyChecksAskedForTooMuch(t *testing.T) {
	_, part, _ := strings.Cut(text(t, "docs/LIMITS.md"), "\n### Some checks of code ask for more than the request\n")
	counted := regexp.MustCompile(`\n  (\d+) of (\d+) sessions that had to change code\n  (.+)\n`).FindStringSubmatch(part)
	if counted == nil {
		t.Fatal("docs/LIMITS.md does not count these sessions")
	}
	var sides []string
	for side := range strings.SplitSeq(counted[3], ", ") {
		_, n, _ := strings.Cut(side, " ")
		sides = append(sides, n)
	}
	if len(sides) != 6 || slices.Min(sides) != "1" || slices.Max(sides) != "3" {
		t.Errorf("the case says one to three on each side, and docs/LIMITS.md counts %s", counted[3])
	}
	theCaseSays(t, fmt.Sprintf("At most %s of the %s coding sessions, one to three on each side, count as wrong only because a check asked for more than their request did; all %[2]s are being judged again.", counted[1], counted[2]))
}

func TestTheCountOfNewTestsIsTheSameEverywhere(t *testing.T) {
	const why = "A cheaper run can leave out a test that the others wrote. Our checks do not see that. We noticed it after the recording and had fixed no rule for it, so it decides nothing: "
	says := why + newTests("")(t) + "."
	theCaseSays(t, says)
	page := strings.ReplaceAll(text(t, findings), "**", "")
	if !strings.Contains(page, why+"<!-- count: newtests -->") {
		t.Errorf("%s does not say %q before the count", findings, why)
	}
	if n := testsOfTheSides(t).withheld; n != 2 || !strings.Contains(page, "Two more jobs cannot be counted") {
		t.Errorf("%d jobs cannot be counted, and %s speaks of two", n, findings)
	}
}

func TestATestIsNewWhenTheFilesWithTestsGetLonger(t *testing.T) {
	changed := func(file, lines string) string {
		return strings.ReplaceAll("diff --git a/FILE b/FILE\nindex 1..2 100644\n--- a/FILE\n+++ b/FILE\n", "FILE", file) + lines
	}
	for name, c := range map[string]struct {
		change string
		is     bool
	}{
		"a new file":                       {changed("set_test.go", "@@ -0,0 +1,2 @@\n+package set\n+func TestSet(t *testing.T) {}\n"), true},
		"one line more in a folder":        {changed("test/set.js", "@@ -7 +7,2 @@\n-a\n+a\n+b\n"), true},
		"a line more in the second place":  {changed("tests/a.js", "@@ -1,2 +1,2 @@\n-a\n+b\n c\n@@ -9,1 +9,2 @@\n c\n+d\n"), true},
		"types with tests":                 {changed("types/index.tst.ts", "@@ -1 +1,2 @@\n a\n+b\n"), true},
		"old values that became new ones":  {changed("test/fixtures.json", "@@ -1,2 +1,2 @@\n-1\n-2\n+3\n+4\n"), false},
		"as many lines gone as came":       {changed("a_test.go", "@@ -1,2 +1,1 @@\n a\n-b\n@@ -9,1 +8,2 @@\n c\n+d\n"), false},
		"only the code":                    {changed("lib/latest.js", "@@ -1 +1,2 @@\n a\n+b\n"), false},
		"the code after a file with tests": {changed("a_test.go", "@@ -1 +1 @@\n-a\n+b\n") + changed("a.go", "@@ -1 +1,2 @@\n a\n+b\n"), false},
		"a line that quotes such a head":   {changed("a.md", "@@ -1 +1,3 @@\n a\n+diff --git a/a_test.go b/a_test.go\n+@@ -1 +1,2 @@\n"), false},
		"nothing":                          {"", false},
	} {
		if hasNewTest(c.change) != c.is {
			t.Errorf("%s: a new test is %t, want %t", name, !c.is, c.is)
		}
	}
}

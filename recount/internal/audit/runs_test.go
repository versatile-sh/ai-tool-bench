package audit

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func auditedRuns(t *testing.T, root, id string) *Report {
	t.Helper()
	a, err := auditCase(root, id, Counters{})
	if err != nil {
		t.Fatal(err)
	}
	return a.report
}

func TestTheInventedRecordingsMatch(t *testing.T) {
	reports, err := All(filepath.Join("..", "..", "testdata", "pairs"), Counters{})
	if err != nil || len(reports) != 4 {
		t.Fatalf("%d reports: %v", len(reports), err)
	}
	for _, report := range reports {
		for _, difference := range report.Differences {
			t.Errorf("%s: %s", report.Case, difference)
		}
		if report.Case != "best" && report.Checked < 1_000 {
			t.Errorf("%s: only %d values were checked", report.Case, report.Checked)
		}
		t.Logf("%s: %d checked, not checked: %v", report.Case, report.Checked, report.Reasons)
	}
}

func TestAChangeInTheTablesOfRecordingsIsFound(t *testing.T) {
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS(filepath.Join("..", "..", "testdata", "pairs"))); err != nil {
		t.Fatal(err)
	}
	var expected []string
	for name, change := range map[string]struct{ file, old, changed, found string }{
		"the middle run of a job in the list of jobs": {
			"results/whole.json", `"no-tool": 0.6751837999999999`, `"no-tool": 0.675388`, "metrics > cost in dollars > no-tool: published 0.675388, recounted 0.6751837999999999",
		},
		"the middle runs of all jobs in the README": {
			"README.md", "cost in dollars: 29.6724 | -1.0% (", "cost in dollars: 29.154 | -1.0% (", "README.md, whole, nothing: published cost in dollars: 29.154, recounted cost in dollars: 29.6724",
		},
		"the change of the middle runs in the README": {
			"README.md", "18.4373 | -38.9% (", "18.4373 | -40.1% (", "README.md, whole, good: published -40.1% (-44.6% to -36.1%), recounted -38.9% (-44.6% to -36.1%)",
		},
		"a recording without a probability": {
			"results/index.json", `"corrected_p": 0.1562`, `"corrected_p": 0`, "first-part > verdicts > bad vs no-tool > corrected_p: published 0, recounted 0.1562",
		},
		"the average of texts on the page of a recording": {
			"results/first-part.md", "is an average in which every project weighs the same", "is the geometric mean of the changes, in which every item weighs the same",
			"results/first-part.md, what a typical change is: published",
		},
		"another project with the largest loss on the page": {
			"results/whole.md", "the largest loss in one project: library-3, 15 of 15 right with no-tool and 14 of 15 with good", "the largest loss in one project: library-4, 15 of 15 right with no-tool and 14 of 15 with good",
			"results/whole.md, good vs no-tool, the largest loss of right and safe: published",
		},
		"a change where no run has the number on every side": {
			"results/whole.json", `"n": 0,`, `"n": 0, "change_pct": 0,`, "change_pct: published 0, and no item is measured on every side",
		},
	} {
		path := filepath.Join(root, change.file)
		content, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Contains(content, []byte(change.old)) {
			t.Fatalf("%s: %s does not contain %q", name, change.file, change.old)
		}
		if err := os.WriteFile(path, bytes.Replace(content, []byte(change.old), []byte(change.changed), 1), 0o600); err != nil {
			t.Fatal(err)
		}
		expected = append(expected, change.found)
	}
	reports, err := All(root, Counters{})
	if err != nil {
		t.Fatal(err)
	}
	var found []string
	for _, report := range reports {
		found = append(found, report.Differences...)
	}
	for _, want := range expected {
		if !strings.Contains(strings.Join(found, "\n"), want) {
			t.Errorf("expected %q in:\n%s", want, strings.Join(found, "\n"))
		}
	}
}

func TestASmallestChangeThatIsNamedLaterIsFound(t *testing.T) {
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS(filepath.Join("..", "..", "testdata", "pairs"))); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "cases", "whole", "case.toml")
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, bytes.Replace(content, []byte("expect_items = 27"), []byte("expect_items = 27\nsmallest_change = 0.05"), 1), 0o600); err != nil {
		t.Fatal(err)
	}
	report := auditedRuns(t, root, "whole")
	if len(report.Differences) < 3 || !strings.HasPrefix(report.Differences[0], "smallest_change: ") {
		t.Errorf("the plan says 5 percent and the result 1 percent: %v", report.Differences)
	}
}

func TestALossNamesTheLimitThatItMissed(t *testing.T) {
	for _, test := range []struct {
		coin, corrected float64
		want            string
	}{{0.0386, 0.0386, lostToLook}, {0.0386, 0.1158, lostToLook}, {0.0129, 0.0387, lostToQuestions}, {0.0215, 0.0215, ""}} {
		if got := lostBy(test.coin, test.corrected, halfLimit); got != test.want {
			t.Errorf("%v and %v: got %q, want %q", test.coin, test.corrected, got, test.want)
		}
	}
}

func TestAChangedValueOfTheRunsIsFound(t *testing.T) {
	for name, change := range map[string][2]string{
		"the pairs with one right side":   {`"only_reference_right": 3`, `"only_reference_right": 2`},
		"the exact test":                  {`"mcnemar_p": 0.3438`, `"mcnemar_p": 0.3437`},
		"the interval over the pairs":     {"\"ci95_over_pairs\": [\n       -1.9", "\"ci95_over_pairs\": [\n       -1.8"},
		"the signed ranks":                {`"signed_rank_p": 0.0039`, `"signed_rank_p": 0.0038`},
		"the corrected probability":       {`"corrected_p": 0.0195`, `"corrected_p": 0.0194`},
		"the number of questions":         {`"questions": 5`, `"questions": 4`},
		"most examples, not the average":  {`"most_only": true,`, ``},
		"a range shown to end at zero":    {"\"verdict\": \"not proven\",\n     \"most_only\": true,", `"verdict": "improves",`},
		"the smallest change of the page": {`"smallest_change": 0.01,`, ``},
		"what a verdict was lost to":      {`"lost_to": "the number of questions"`, `"lost_to": "the first part of a recording"`},
		"a sentence about all other jobs": {`"general": false`, `"general": true`},
		"the project with the worst loss": {`"largest_loss": {`, `"largest_loss_": {`},
		"the jobs that have any":          {`"jobs_with_any": 9`, `"jobs_with_any": 10`},
		"a change that most do not have":  {`"only_totals": "in most jobs both sides have none, so only the totals say something",`, `"geomean_change_pct": 100,`},
	} {
		root := t.TempDir()
		if err := os.CopyFS(root, os.DirFS(filepath.Join("..", "..", "testdata", "pairs"))); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(root, "results", "whole.json")
		content, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Contains(content, []byte(change[0])) {
			t.Errorf("%s: the result does not contain %q", name, change[0])
			continue
		}
		if err := os.WriteFile(path, bytes.Replace(content, []byte(change[0]), []byte(change[1]), 1), 0o600); err != nil {
			t.Fatal(err)
		}
		if report := auditedRuns(t, root, "whole"); len(report.Differences) == 0 {
			t.Errorf("%s: nobody noticed the change", name)
		}
	}
}

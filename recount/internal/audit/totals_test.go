package audit

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestTheSentenceAboutLuckHasOneDigitAfterThePoint(t *testing.T) {
	t.Parallel()
	for name, one := range map[string]struct {
		luck, said string
		wrong      int
	}{
		"nothing is expected to be false": {"0", "0.0", 0},
		"a whole number":                  {"3", "3.0", 0},
		"a whole number without its zero": {"3", "3", 2},
		"rounded up":                      {"0.12", "0.2", 0},
		"rounded to the nearest":          {"0.12", "0.1", 2},
	} {
		root := t.TempDir()
		if err := os.Mkdir(filepath.Join(root, "docs"), 0o750); err != nil {
			t.Fatal(err)
		}
		page := "# A page\n\nOver the whole benchmark, 40 comparisons were tested and 9 claim a saving, with or without quality. " +
			"7 of these also survive when all 40 questions are corrected together (Holm). " +
			"At most about " + one.said + " of the 9 are expected to be false (Benjamini and Hochberg).\n"
		for _, name := range []string{"README.md", "docs/METHOD.md"} {
			if err := os.WriteFile(filepath.Join(root, name), []byte(page), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		report := newReport("index")
		index := parsed(t, fmt.Sprintf(`{"verdicts": 40, "luck": {"improves": 9, "survive": 7, "expected_false": %s}}`, one.luck))
		if err := auditTotals(report, root, index); err != nil {
			t.Fatal(err)
		}
		if len(report.Differences) != one.wrong || report.Checked != 2 {
			t.Errorf("%s: %d checked, %q", name, report.Checked, report.Differences)
		}
	}
}

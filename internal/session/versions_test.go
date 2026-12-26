package session

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestThePageAlsoCountsWithoutTheRuleAboutThePromisedVersion(t *testing.T) {
	fails := func(names ...string) func(*Row) {
		return func(row *Row) {
			row.Passed, row.Correct, row.Checks = false, false, []Verdict{{Name: "builds", About: Works, Passed: true}, {Name: promisedPart, About: Careful, Passed: true}}
			for _, name := range names {
				for i := range row.Checks {
					row.Checks[i].Passed = row.Checks[i].Passed && row.Checks[i].Name != name
				}
			}
		}
	}
	p, root, from := realPlan(t), t.TempDir(), t.TempDir()
	special := []changed{
		{"rtk", 1, liked, fails(promisedPart), new(false), new(false), new(false)},
		{"rtk", 2, refused, fails(promisedPart), new(false), new(false), new(false)},
		{"caveman", 1, liked, fails(promisedPart, "builds"), new(false), new(false), new(false)},
	}
	publication := Publication{Plan: p, Size: p.Sizes["normal"], Declared: ownCase, Cases: filepath.Join(root, "cases"), Root: root, From: from}
	publication.Readings = readChanged(t, root, PassedFolder, map[string]bool{usual: true, refused: false, liked: true})
	id, err := publication.Write(withChanges(t, p, from, special))
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(publication.Cases, id)
	if err := Recount(dir); err != nil {
		t.Error(err)
	}
	text, err := os.ReadFile(filepath.Join(dir, "case.toml"))
	if err != nil || !strings.Contains(string(text), "wrong for this reason alone: rtk 1.") {
		t.Errorf("the page does not say which side the rule touches: %v", err)
	}
	rows, err := os.ReadFile(filepath.Join(dir, MeasuresFile))
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(rows), `"passed_any_version": true`) - strings.Count(string(rows), `"passed": true`); n != 1 {
		t.Errorf("%d more sessions are right without the rule", n)
	}
}

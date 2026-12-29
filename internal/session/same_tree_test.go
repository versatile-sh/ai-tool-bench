package session

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const (
	treesFile = "testdata/same-tree.tsv"
	treesHead = "project\tcommit\tthe copy that the recorder commits\n"
	sameTree  = "same"
	otherTree = "other"
)

func comparedPins(t *testing.T) (all map[string]Input, recorded map[string][]string) {
	t.Helper()
	files, err := filepath.Glob("../../sessions/*.toml")
	nested, wrong := filepath.Glob("../../sessions/*/plan.toml")
	skills, bad := filepath.Glob("../../sessions/skills/*/plan.toml")
	if err != nil || wrong != nil || bad != nil {
		t.Fatal(err, wrong, bad)
	}
	all, recorded = map[string]Input{}, map[string][]string{}
	for _, file := range slices.Concat(files, nested, skills) {
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(raw), "HEAD^{tree}") {
			continue
		}
		p, err := Load(t.Context(), file, nil)
		if err != nil {
			t.Fatal(err)
		}
		inSize := map[string]bool{}
		for _, size := range p.Sizes {
			for _, task := range p.Work(size) {
				inSize[task.ID] = true
			}
		}
		for _, task := range p.Queue {
			in := p.Inputs[task.Repo]
			key := in.URL + "\t" + in.Commit
			all[key] = in
			if inSize[task.ID] {
				recorded[key] = append(recorded[key], filepath.Base(file)+": "+task.ID)
			}
		}
	}
	return all, recorded
}

// A project with line endings that Git changes gets another tree when it is committed again. Its preparation then fails in
// the middle of a recording, as it did in the project iris on 29 December 2026.
func TestEveryRecordedProjectKeepsItsTreeWhenItIsCommittedAgain(t *testing.T) {
	raw, err := os.ReadFile(treesFile)
	if err != nil {
		t.Fatal(err)
	}
	list, found := strings.CutPrefix(string(raw), treesHead)
	if !found {
		t.Fatalf("%s has another first line", treesFile)
	}
	is := map[string]string{}
	for line := range strings.Lines(list) {
		at := strings.LastIndex(line, "\t")
		is[line[:at]] = strings.TrimSpace(line[at+1:])
	}
	all, recorded := comparedPins(t)
	if len(all) == 0 {
		t.Fatal("no plan compares trees")
	}
	for key := range all {
		if is[key] != sameTree && is[key] != otherTree {
			t.Errorf("%s is not in %s: go test -tags dry -run TestDryTheTreesAreAsListed ./internal/session writes it", key, treesFile)
		}
	}
	for key, jobs := range recorded {
		if is[key] == otherTree {
			t.Errorf("%s gets another tree, so these jobs cannot start: %v", key, jobs)
		}
	}
	for key := range is {
		if _, used := all[key]; !used {
			t.Errorf("no plan has %s any more", key)
		}
	}
}

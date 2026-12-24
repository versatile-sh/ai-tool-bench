package session

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/blind"
)

const (
	changedJob = "fix-toml"
	usual      = "+ one\n"
	refused    = "+ two\n"
	liked      = "+ three\n"
	unreadOne  = "+ four\n"
	signed     = "+ author = someone@host.org\n"
)

type changed struct {
	arm                    string
	run                    int
	text                   string
	spoil                  func(*Row)
	alone, correct, passed *bool
}

func refusedBy(row *Row) { row.Passed, row.Correct = false, false }

func withChanges(t *testing.T, p *Plan, from string, special []changed) *Recording {
	t.Helper()
	rec := madeUp(t, p, p.Sizes["normal"])
	rec.Tasks.Set(changedJob, TaskText{Requests: []Wording{{ID: "1", Text: freeRequest}}})
	for i := range rec.Sessions {
		if row := &rec.Sessions[i]; row.Task == changedJob {
			one := changeOf(row, special)
			one.spoil(row)
			row.Request, row.Diff = &Asked{ID: "1"}, row.folder()+"/"+changesFile
			store(t, from, row.Diff, one.text)
		}
	}
	return rec
}

func changeOf(row *Row, special []changed) changed {
	if i := slices.IndexFunc(special, func(c changed) bool { return c.arm == row.Arm && c.run == row.Run }); i >= 0 {
		return special[i]
	}
	return changed{text: usual, spoil: func(*Row) {}, alone: new(true), correct: new(true), passed: new(true)}
}

func TestAChangeIsRightWhenTheCheckAndTheReadersSaySo(t *testing.T) {
	p, root, from := realPlan(t), t.TempDir(), t.TempDir()
	nothing, yes, no := func(*Row) {}, new(true), new(false)
	filled := "diff --git a/map/a.txt b/map/a.txt\nnew file mode 100644\n" + strings.Repeat("+ five\n", longChange/7)
	special := []changed{
		{"rtk", 1, refused, nothing, yes, no, no},
		{"caveman", 1, liked, refusedBy, no, no, no},
		{"ponytail", 1, unreadOne, refusedBy, no, no, no},
		{"rtk", 2, "", refusedBy, no, no, no},
		{"caveman", 2, liked, func(row *Row) {
			refusedBy(row)
			row.Status, row.Finished, row.CheckBroken = TimedOut, false, "too slow"
		}, nil, nil, nil},
		{"ponytail", 2, liked, func(row *Row) { row.Passed, row.Safe = false, new(false) }, no, yes, no},
		{"rtk", 3, signed, nothing, yes, yes, yes},
		{"caveman", 3, filled, nothing, yes, yes, yes},
	}
	publication := Publication{Plan: p, Size: p.Sizes["normal"], Declared: ownCase, Cases: filepath.Join(root, "cases"), Root: root, From: from}
	publication.Readings = readChanged(t, root, PassedFolder, map[string]bool{usual: true, refused: false, liked: true, signed: true, filled: true})
	id, err := publication.Write(withChanges(t, p, from, special))
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(publication.Cases, id)
	if err := Recount(dir); err != nil {
		t.Error(err)
	}
	if text, err := os.ReadFile(filepath.Join(dir, "case.toml")); err != nil || !strings.Contains(string(text), "let 13 changes pass, and readers who did not see the side called some of them wrong: rtk 1.") {
		t.Errorf("the page does not say how often the readers refuse what passed: %v", err)
	}
	rec, rows := &Recording{}, []Measures{}
	for name, into := range map[string]any{RecordingFile: rec, MeasuresFile: &rows} {
		raw, err := os.ReadFile(filepath.Join(dir, name))
		if err := errors.Join(err, json.Unmarshal(raw, into)); err != nil {
			t.Fatal(err)
		}
	}
	proof := ""
	for i, row := range rec.Comparable() {
		m := rows[i]
		if row.Task != changedJob {
			if row.ReadAs != "" || m.PassesCheck != nil || !*m.Passed {
				t.Fatalf("the readers of changes touch another job: %s", asJSON(t, m))
			}
			continue
		}
		want, name := changeOf(&row, special), ""
		if want.text != "" {
			name = blind.ID(changedJob, freeRequest, want.text)
		}
		if row.ReadAs != name || (row.WorkWithheld != "") != (want.text == signed) {
			t.Errorf("%s, run %d is read as %q and withheld as %q", row.Arm, row.Run, row.ReadAs, row.WorkWithheld)
		}
		if !reflect.DeepEqual(m.PassesCheck, want.alone) || !reflect.DeepEqual(m.Correct, want.correct) || !reflect.DeepEqual(m.Passed, want.passed) {
			t.Errorf("%s, run %d: %s", row.Arm, row.Run, asJSON(t, m))
		}
		proof = max(proof, row.Diff)
	}
	store(t, dir, proof, "+ something else\n")
	if err := Recount(dir); err == nil || !strings.Contains(err.Error(), "not the one that its readers got") {
		t.Errorf("another change gives %v", err)
	}
}

func TestAChangeThatPassedWaitsForItsReaders(t *testing.T) {
	p, root, from := realPlan(t), t.TempDir(), t.TempDir()
	publication := Publication{Plan: p, Size: p.Sizes["normal"], Declared: ownCase, Cases: filepath.Join(root, "cases"), Root: root, From: from}
	rec := withChanges(t, p, from, []changed{{arm: "rtk", run: 1, text: refused, spoil: func(*Row) {}}})
	all, some := map[string]bool{usual: true, refused: false}, map[string]bool{usual: true}
	store(t, root, PassedFolder+"/"+changedJob+".md", "what was asked for")
	for words, files := range map[string][]string{
		"1 jobs have an answer or a change that two readers have to judge first": nil,
		"nobody has read what fix-toml changed in run 1":                         readChanged(t, t.TempDir(), PassedFolder, some),
		"no readings of the job fix-toml with " + PassedFolder:                   readChanged(t, t.TempDir(), ChangesFolder, all),
	} {
		store(t, root, "sessions/readings/CHANGES.md", "how to judge")
		publication.Readings = files
		if id, err := publication.Write(rec); err == nil || !strings.Contains(err.Error(), words) {
			t.Errorf("without %q: %s is published, %v", words, id, err)
		}
	}
}

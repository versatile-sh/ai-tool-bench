package session

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestARequestWithTwoMeaningsIsNeitherRightNorWrongOnAnySide(t *testing.T) {
	p, root, from := realPlan(t), t.TempDir(), t.TempDir()
	rec := withChanges(t, p, from, nil)
	for i := range rec.Sessions {
		if row := &rec.Sessions[i]; row.Task == changedJob && row.Run == 1 {
			row.judge(Checked{Verdicts: []Verdict{{Name: "builds", About: Works, Passed: row.Arm == "rtk"}, {Name: promisedPart, About: Careful}}, NotJudged: true})
			if row.Request.ID = "1"; !row.undecided() || row.unjudged() || !strings.HasPrefix(row.verdict(), "not judged, because") {
				t.Errorf("%s: %s", row.Arm, row.verdict())
			}
			store(t, from, row.Diff, unreadOne)
		}
	}
	publication := Publication{Plan: p, Size: p.Sizes["normal"], Declared: ownCase, Cases: filepath.Join(root, "cases"), Root: root, From: from}
	publication.Readings = readChanged(t, root, PassedFolder, map[string]bool{usual: true})
	id, err := publication.Write(rec)
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(publication.Cases, id)
	if err := Recount(dir); err != nil {
		t.Error(err)
	}
	text, err := os.ReadFile(filepath.Join(dir, "case.toml"))
	if err != nil || !strings.Contains(string(text), fmt.Sprintf("%s 1, %d sessions.", changedJob, len(p.Arms))) {
		t.Errorf("the page does not say what is not judged: %v", err)
	}
	raw, err := os.ReadFile(filepath.Join(dir, MeasuresFile))
	if err != nil {
		t.Fatal(err)
	}
	rows := []Measures{}
	if err := json.Unmarshal(raw, &rows); err != nil {
		t.Fatal(err)
	}
	left := map[string]bool{}
	for _, m := range rows {
		open := m.Task == changedJob && m.Run == 1
		if (m.Passed == nil) != open || (m.Correct == nil) != open || (m.PassedAnyVersion == nil) != open || m.CostUSD == nil {
			t.Errorf("%s %s run %d is published as %+v", m.Task, m.Arm, m.Run, m)
		}
		if open {
			left[m.Arm] = true
		}
	}
	if len(left) != len(p.Arms) {
		t.Errorf("the request left the count on %d of %d sides", len(left), len(p.Arms))
	}
}

func TestAJobSaysWhichOfItsRequestsAreNotJudged(t *testing.T) {
	job := Task{Requests: []Wording{{ID: "a", Style: Styles[0], Text: "can it do that"}}, Checks: Checks{NotJudged: []string{"b"}}}
	if err := job.validateRequests(); err == nil || !strings.Contains(err.Error(), `"b"`) {
		t.Errorf("a request that is not there is not judged: %v", err)
	}
	job.Checks.NotJudged[0] = "a"
	if err := job.validateRequests(); err != nil {
		t.Error(err)
	}
	for wording, want := range map[string]bool{"a": true, "": false} {
		s := newStage()
		r, _ := recordedJob(t, s)
		task := r.Plan.Queue[0]
		task.Checks.NotJudged, task.wording = []string{"a"}, wording
		s.files["check"] = "PASS job\nPASS empty\nPASS escape\n"
		done, err := r.Plan.Check(t.Context(), s.run, map[string]string{}, task, t.TempDir())
		if err != nil || done.NotJudged != want {
			t.Errorf("request %q: %t, %v", wording, done.NotJudged, err)
		}
	}
}

func TestTheRequestsForTheNextRecordingAreNew(t *testing.T) {
	files, err := filepath.Glob("../../sessions/tasks/*/requests-next.toml")
	if err != nil || len(files) == 0 {
		t.Fatalf("no request waits for the next recording: %v", err)
	}
	for _, name := range files {
		next := struct {
			Request []struct {
				Wording
				Replaces string `toml:"replaces"`
				Why      string `toml:"why"`
			} `toml:"request"`
		}{}
		if err := strict(name, &next); err != nil {
			t.Fatal(err)
		}
		job := Task{Dir: filepath.Dir(name)}
		if err := job.loadRequests(); err != nil {
			t.Fatal(err)
		}
		for _, one := range next.Request {
			old := slices.IndexFunc(job.Requests, func(w Wording) bool { return w.ID == one.Replaces })
			if old < 0 || one.Why == "" || one.Style != job.Requests[old].Style || one.Text == job.Requests[old].Text {
				t.Errorf("%s: %q replaces %q", name, one.ID, one.Replaces)
			}
			job.Requests = append(job.Requests, one.Wording)
		}
		if err := job.validateRequests(); err != nil {
			t.Error(err)
		}
	}
}

package session

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
	"github.com/versatile-sh/ai-tool-bench/internal/sandbox"
)

func recordedText(t *testing.T, r *Recorder, file string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(r.Out, file))
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func asJSON(t *testing.T, value any) string {
	t.Helper()
	raw, err := result.JSON(value)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func TestASessionJudgedLaterGetsTheSameVerdict(t *testing.T) {
	now, _ := recordedJob(t, newStage())
	_, want := saved(t, now)
	s := newStage()
	r, plan := recorder(t, s, 2, 100), now.Plan
	r.Plan, r.JudgeLater = plan, true
	hidden := filepath.Join(plan.Queue[0].Dir, checkFolder)
	if err := os.Rename(hidden, hidden+".later"); err != nil {
		t.Fatal(err)
	}
	record(t, r)
	if s.count("check") != 0 || s.count("keep") != 6 {
		t.Errorf("%d checks ran and %d sessions kept their work", s.count("check"), s.count("keep"))
	}
	for file, fields := range map[string][]string{"sessions.json": {"passed", "correct", "safe", "checks"}, "measures.json": {"passed", "correct", "safe"}} {
		for _, field := range fields {
			if n := strings.Count(recordedText(t, r, file), `"`+field+`": null`); n != 6 {
				t.Errorf("%s has %d empty fields %s", file, n, field)
			}
		}
	}
	if err := os.Rename(hidden+".later", hidden); err != nil {
		t.Fatal(err)
	}
	if _, err := plan.Read(r.Out); err == nil || !strings.Contains(err.Error(), "no check has judged") {
		t.Errorf("a recording without verdicts was read: %v", err)
	}
	if rec := record(t, r); len(rec.Sessions) != 6 {
		t.Errorf("a recording to be judged later went on with %d sessions", len(rec.Sessions))
	}
	r.JudgeLater = false
	if _, err := r.Record(t.Context()); err == nil || !strings.Contains(err.Error(), "no check has judged") {
		t.Errorf("verdicts now and later were mixed: %v", err)
	}
	if out := judged(t, judging(r, nil)); out.Judged != 6 || out.Changed != 0 || out.Problems != nil {
		t.Errorf("%+v", out)
	}
	got, err := plan.Read(r.Out)
	if err != nil {
		t.Fatal(err)
	}
	for i := range got.Sessions {
		row, old := got.Sessions[i], want.Sessions[slices.IndexFunc(want.Sessions, func(one Row) bool { return one.folder() == got.Sessions[i].folder() })]
		if row.Judged == nil || row.Judged.Before != nil || recordedText(t, r, row.CheckOutput) != s.files["check"] {
			t.Errorf("the row says %+v", row.Judged)
		}
		row.Judged, row.CheckOutput, row.Settings, row.StartDelayMS = nil, old.CheckOutput, old.Settings, old.StartDelayMS
		row.ModelMS, row.Trace, row.Breaks = nil, nil, nil
		if got, want := asJSON(t, row), asJSON(t, old); got != want {
			t.Errorf("judged later: %s\nat once: %s", got, want)
		}
	}
	if rec := record(t, r); len(rec.Sessions) != 6 {
		t.Errorf("a judged recording went on with %d sessions", len(rec.Sessions))
	}
}

func TestRealWorkIsJudgedLaterAsAtOnce(t *testing.T) {
	r := realWork(t)
	known := func(row Row) string {
		lines := strings.SplitAfter(recordedText(t, r, row.CheckOutput), "\n")
		return strings.Join(slices.DeleteFunc(lines, func(line string) bool { return strings.Contains(line, "program") }), "")
	}
	want := map[string]string{}
	for _, row := range record(t, r).Sessions {
		want[row.Arm] = known(row)
	}
	r.Out, r.JudgeLater, r.Each, r.Places = t.TempDir(), true, 1, nil
	for name := range strings.SplitSeq(sandbox.WholeCores(1), ",") {
		r.Places = append(r.Places, []string{name})
	}
	for _, row := range record(t, r).Sessions {
		if row.Status != Ended || !row.unjudged() || row.Processors != 1 {
			t.Errorf("%s: %s, %s, %+v", row.Arm, row.Status, row.Detail, row.Checks)
		}
	}
	if out := judged(t, judging(r, nil)); out.Judged != 2 || out.Problems != nil {
		t.Errorf("%+v", out)
	}
	_, rec := saved(t, r)
	for _, row := range rec.Sessions {
		if got := known(row); !row.Correct || got != want[row.Arm] || strings.Count(got, "\n") < 12 {
			t.Errorf("%s: judged later the checks saw\n%s\nand at once\n%s", row.Arm, got, want[row.Arm])
		}
	}
}

func TestWorkThatCannotBeKeptIsJudgedAtOnce(t *testing.T) {
	for name, c := range map[string]struct {
		diff   string
		hidden bool
		checks int
	}{
		"kept": {"+line\n", true, 0}, "a repository inside": {"x\n+Subproject commit 1\n", true, 3}, "no check yet": {"x\n+Subproject commit 1\n", false, 0},
	} {
		t.Run(name, func(t *testing.T) {
			s := newStage()
			s.files["diff"] = c.diff
			r := recorder(t, s, 1, 100)
			r.JudgeLater, r.Plan.Queue[0].Dir = true, filepath.Join(r.Plan.Dir, "t")
			if write(t, filepath.Join(r.Plan.Dir, "t/task.toml"), ""); c.hidden {
				write(t, filepath.Join(r.Plan.Dir, "t/check/check.sh"), "")
			}
			for _, row := range record(t, r).Sessions {
				if row.unjudged() != (c.checks == 0) || row.Correct != (c.checks > 0) || row.Diff == "" {
					t.Errorf("%s: %+v", row.Arm, row)
				}
			}
			if s.count("check") != c.checks {
				t.Errorf("%d checks ran", s.count("check"))
			}
		})
	}
}

func TestOnlyAJobWithOneSessionIsJudgedLater(t *testing.T) {
	s := newStage()
	r := recorder(t, s, 1, 100)
	r.JudgeLater, r.Plan.Queue[0].Second = true, []Second{{Side: "same"}}
	if _, err := r.Record(t.Context()); err == nil || !strings.Contains(err.Error(), "second session") || len(s.boxes) != 0 {
		t.Errorf("%v after %d containers", err, len(s.boxes))
	}
}

func TestARowThatWasNotJudgedSaysSo(t *testing.T) {
	for _, row := range []Row{{Passed: true, WorkSettings: "a", CheckSettings: "b"}, {WorkSettings: "a"}, {Passed: true}, {Second: []Row{{WorkSettings: "a"}}}} {
		row.Reply = "a < b && c > d"
		raw, err := json.Marshal(row)
		if err != nil {
			t.Fatal(err)
		}
		var said struct {
			Passed, Correct *bool
			Reply           string
			Second          []struct{ Passed *bool }
		}
		if err := json.Unmarshal(raw, &said); err != nil {
			t.Fatal(err)
		}
		if (said.Passed == nil) != row.unjudged() || (said.Correct == nil) != row.unjudged() || said.Reply != row.Reply || (len(said.Second) == 1 && said.Second[0].Passed != nil) {
			t.Errorf("%+v is written as %s", row, raw)
		}
	}
}

func TestABusyComputerStopsNoStepBesideASession(t *testing.T) {
	first, _ := recordedJob(t, newStage())
	s := newStage()
	r := recorder(t, s, 1, 100)
	r.Plan, r.JudgeLater = first.Plan, true
	record(t, r)
	judged(t, judging(r, nil))
	for _, kind := range []string{"seed", "begin", "keep", "apply"} {
		if s.count(kind) == 0 || slices.ContainsFunc(s.boxes[kind], func(box sandbox.Box) bool { return box.Timeout < 10*time.Minute }) {
			t.Errorf("%d steps of the kind %s, and one of them may be cut on a busy computer", s.count(kind), kind)
		}
	}
}

package session

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
	"github.com/versatile-sh/ai-tool-bench/internal/sandbox"
)

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := errors.Join(os.MkdirAll(filepath.Dir(path), 0o750), os.WriteFile(path, []byte(text), 0o600)); err != nil {
		t.Fatal(err)
	}
}

func recordedJob(t *testing.T, s *stage) (r *Recorder, before *Plan) {
	t.Helper()
	r = recorder(t, s, 2, 100)
	r.Plan.Queue[0].Dir = filepath.Join(r.Plan.Dir, "tasks", "t")
	for name, text := range map[string]string{"lib/tool.sh": "1", "tasks/t/check/check.sh": "1", "tasks/t/start.patch": "1", "tasks/t/proof.json": "1"} {
		write(t, filepath.Join(r.Plan.Dir, name), text)
	}
	record(t, r)
	old := *r.Plan
	old.Dir, old.Queue = t.TempDir(), slices.Clone(old.Queue)
	old.Queue[0].Dir = filepath.Join(old.Dir, "tasks", "t")
	if err := copyTree(r.Plan.Dir, old.Dir); err != nil {
		t.Fatal(err)
	}
	return r, &old
}

func judging(r *Recorder, before *Plan) *Judging {
	return &Judging{Recorder: Recorder{Plan: r.Plan, Out: r.Out, Engine: r.Engine, Fetch: r.Fetch, Lookup: r.Lookup, Now: r.Now, Commit: "later"}, Recorded: before, AtOnce: 2}
}

func judged(t *testing.T, j *Judging) Judgement {
	t.Helper()
	out, err := j.Judge(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func saved(t *testing.T, r *Recorder) (raw []byte, rec *Recording) {
	t.Helper()
	raw, err := os.ReadFile(r.file())
	if err != nil {
		t.Fatal(err)
	}
	rec = &Recording{}
	if err := json.Unmarshal(raw, rec); err != nil {
		t.Fatal(err)
	}
	return raw, rec
}

func TestTheSameChecksGiveTheSameRows(t *testing.T) {
	r, before := recordedJob(t, newStage())
	first, _ := saved(t, r)
	j := judging(r, before)
	j.Compare = true
	if out := judged(t, j); out.Judged != 6 || out.Changed != 0 || len(out.Answers) != 0 || out.Problems != nil {
		t.Errorf("judged with the same checks: %+v", out)
	}
	j.Compare = false
	if out := judged(t, j); out.Judged != 0 {
		t.Errorf("%d sessions were judged again without a reason", out.Judged)
	}
	if again, _ := saved(t, r); !bytes.Equal(first, again) {
		t.Error("the recording changed")
	}
	if _, err := r.Plan.Read(r.Out); err != nil {
		t.Error(err)
	}
}

func TestAChangedCheckChangesOnlyItsVerdict(t *testing.T) {
	s := newStage()
	r, before := recordedJob(t, s)
	raw, first := saved(t, r)
	write(t, filepath.Join(r.Plan.Dir, "tasks/t/check/check.sh"), "2")
	s.files["check"] = "PASS job\nPASS empty\nPASS escape\n"
	if _, err := r.Plan.Read(r.Out); err == nil || !strings.Contains(err.Error(), "sessions judge") {
		t.Errorf("a recording with other checks was read: %v", err)
	}
	out := judged(t, judging(r, before))
	if out.Judged != 6 || out.Changed != 6 || !maps.Equal(out.Answers, map[string]int{"t, escape": 6}) || out.Problems != nil {
		t.Errorf("judged with one better check: %+v", out)
	}
	_, rec := saved(t, r)
	for i, row := range rec.Sessions {
		old := first.Sessions[i]
		if !row.Passed || !row.Correct || !*row.Safe || old.Passed || row.Judged == nil || row.Judged.Commit != "later" || row.Judged.At != "1970-01-01T00:00:00Z" || !reflect.DeepEqual(row.Judged.Before, old.Checks) {
			t.Fatalf("the row says passed %t, %+v", row.Passed, row.Judged)
		}
		if text, err := os.ReadFile(filepath.Join(r.Out, row.CheckOutput)); err != nil || row.CheckOutput == old.CheckOutput || string(text) != s.files["check"] {
			t.Errorf("%s has %q, %v", row.CheckOutput, text, err)
		}
		if text, err := os.ReadFile(filepath.Join(r.Out, old.CheckOutput)); err != nil || !strings.Contains(string(text), "FAIL escape") {
			t.Errorf("the first answer of the checks is gone: %q, %v", text, err)
		}
		row.Judged, row.CheckSettings, row.Checks, row.CheckOutput, row.Passed, row.Safe = nil, old.CheckSettings, old.Checks, old.CheckOutput, old.Passed, old.Safe
		if !reflect.DeepEqual(row, old) {
			t.Errorf("more than the verdict changed: %+v\nwas %+v", row, old)
		}
	}
	if kept, err := os.ReadFile(filepath.Join(r.Out, recordedFile)); err != nil || !bytes.Equal(kept, raw) {
		t.Errorf("the first recording was not kept: %v", err)
	}
	if _, err := r.Plan.Read(r.Out); err != nil {
		t.Errorf("a judged recording was refused: %v", err)
	}
	if rec, err := r.Record(t.Context()); err != nil || len(rec.Sessions) != 6 {
		t.Errorf("a judged recording cannot go on: %v", err)
	}

	write(t, filepath.Join(r.Plan.Dir, "lib/tool.sh"), "2")
	if _, err := r.Plan.Read(r.Out); err == nil || !strings.Contains(err.Error(), "other checks") {
		t.Errorf("a recording that older checks judged was read: %v", err)
	}
	s.files["check"] = "PASS job\n"
	if out := judged(t, judging(r, nil)); out.Judged != 6 || out.Changed != 6 || len(out.Answers) != 2 {
		t.Errorf("judged a third time: %+v", out)
	}
	if _, rec := saved(t, r); rec.Sessions[0].Passed || !reflect.DeepEqual(rec.Sessions[0].Judged.Before, first.Sessions[0].Checks) {
		t.Errorf("the row says %+v", rec.Sessions[0].Judged)
	}
	if kept, err := os.ReadFile(filepath.Join(r.Out, recordedFile)); err != nil || !bytes.Equal(kept, raw) {
		t.Errorf("the first recording was replaced: %v", err)
	}
}

func TestACheckLearnsWhichRequestItJudges(t *testing.T) {
	s := newStage()
	r := recorder(t, s, 3, 100)
	job := &r.Plan.Queue[0]
	job.Dir, job.Prompt, job.order = filepath.Join(r.Plan.Dir, "tasks", "t"), "", []int{1, 0}
	job.Requests = []Wording{{"rough", "short", "fix my parser pls"}, {"long", "detailed", "Please repair the parser."}}
	write(t, filepath.Join(job.Dir, "check/check.sh"), "1")
	rec := record(t, r)
	for i, box := range s.boxes["check"] {
		if want := []string{"long", "rough", "long"}[i/3]; box.Env["REQUEST"] != want {
			t.Errorf("check %d gets the request %q, and the session got %s", i+1, box.Env["REQUEST"], want)
		}
	}
	write(t, filepath.Join(job.Dir, "check/check.sh"), "2")
	before := len(s.boxes["check"])
	if out := judged(t, judging(r, nil)); before != 9 || out.Judged != 9 {
		t.Fatalf("%d sessions were judged, and then %d", before, out.Judged)
	}
	again := map[string]string{}
	for _, box := range s.boxes["check"][before:] {
		again[filepath.Base(box.Work)] = box.Env["REQUEST"]
	}
	for _, row := range rec.Sessions {
		if got, ok := again[strings.ReplaceAll(row.folder(), "/", "-")]; !ok || got != row.Request.ID {
			t.Errorf("judged again, the check of %s gets the request %q, and the session got %s", row.folder(), got, row.Request.ID)
		}
	}
}

func TestOnlyChecksMayChangeAfterARecording(t *testing.T) {
	same := func(*Plan) {}
	for name, c := range map[string]struct {
		file   string
		change func(*Plan)
		judged int
		fine   bool
	}{
		"nothing":             {"", same, 0, true},
		"the check folder":    {"tasks/t/check/check.sh", same, 6, true},
		"a new check file":    {"tasks/t/check/more.txt", same, 6, true},
		"the shared library":  {"lib/tool.sh", same, 6, true},
		"the list of checks":  {"", func(p *Plan) { p.Queue[0].Checks.Careful = nil }, 6, true},
		"a promised version":  {"promised/check.sh", func(p *Plan) { p.Queue[0].Checks.Promised = "go 1.10" }, 6, true},
		"no promised version": {"promised/check.sh", same, 0, true},
		"the check command":   {"", func(p *Plan) { p.CheckCommand = "another" }, 6, true},
		"the time of a check": {"", func(p *Plan) { p.CheckSeconds = 600 }, 6, true},
		"the facts":           {"tasks/t/facts.toml", same, 0, true},
		"the start":           {"tasks/t/start.patch", same, 0, false},
		"a person":            {"tasks/t/person.toml", same, 0, false},
		"the request":         {"", func(p *Plan) { p.Queue[0].Prompt = "do more" }, 0, false},
		"the wordings":        {"", func(p *Plan) { p.Queue[0].Requests = []Wording{{ID: "a", Style: Styles[0], Text: "do"}} }, 0, false},
		"the settings":        {"", func(p *Plan) { p.Queue[0].Env = map[string]string{"A": "1"} }, 0, false},
		"a side":              {"", func(p *Plan) { p.Arms[1].Flags = "--more" }, 0, false},
		"another side":        {"", func(p *Plan) { p.Arms = p.Arms[:2] }, 0, false},
		"the library":         {"", func(p *Plan) { p.Inputs = map[string]Input{"": {Commit: "2"}} }, 0, false},
		"a limit":             {"", func(p *Plan) { p.SessionTimeout.Duration++ }, 0, false},
		"the preparation":     {"", func(p *Plan) { p.Prepare = "true" }, 0, false},
	} {
		t.Run(name, func(t *testing.T) {
			r, before := recordedJob(t, newStage())
			r.Plan.Arms = slices.Clone(r.Plan.Arms)
			if c.change(r.Plan); c.file != "" {
				write(t, filepath.Join(r.Plan.Dir, c.file), "2")
			}
			out, err := judging(r, before).Judge(t.Context())
			if (err == nil) != c.fine || out.Judged != c.judged {
				t.Errorf("%d sessions were judged, %v", out.Judged, err)
			}
			if _, err := r.Plan.Read(r.Out); (err == nil) != c.fine {
				t.Errorf("reading it gives %v", err)
			}
		})
	}
}

func TestAChangedProofNeedsNoNewVerdict(t *testing.T) {
	r, before := recordedJob(t, newStage())
	raw, _ := saved(t, r)
	write(t, filepath.Join(r.Plan.Dir, "tasks/t/proof.json"), "2")
	write(t, filepath.Join(r.Plan.Dir, "tasks/t/wrong-9.patch"), "2")
	if _, err := r.Plan.Read(r.Out); err != nil {
		t.Errorf("a recording whose proof changed was refused: %v", err)
	}
	if out := judged(t, judging(r, nil)); out.Judged != 0 {
		t.Errorf("%d sessions were judged", out.Judged)
	}
	if again, _ := saved(t, r); !bytes.Equal(raw, again) {
		t.Error("the recording changed")
	}

	var older map[string]any
	if err := json.Unmarshal(raw, &older); err != nil {
		t.Fatal(err)
	}
	for _, row := range older["sessions"].([]any) {
		delete(row.(map[string]any), "work_settings")
		delete(row.(map[string]any), "check_settings")
	}
	short, err := result.JSON(older)
	if err != nil {
		t.Fatal(err)
	}
	write(t, r.file(), string(short))
	if _, err := r.Plan.Read(r.Out); err == nil {
		t.Error("a recording with one fingerprint for everything was read after a change")
	}
	if _, err := judging(r, nil).Judge(t.Context()); err == nil || !strings.Contains(err.Error(), "--recorded") {
		t.Errorf("nobody said which commit it needs: %v", err)
	}
	if out := judged(t, judging(r, before)); out.Judged != 0 {
		t.Errorf("%d sessions were judged", out.Judged)
	}
	if _, err := r.Plan.Read(r.Out); err != nil {
		t.Errorf("a recording whose proof changed was refused after its fingerprints were read: %v", err)
	}
	if again, _ := saved(t, r); !bytes.Equal(raw, again) {
		t.Error("the fingerprints are not the ones of the recording")
	}
}

func TestASessionWithoutItsChangesHasNoVerdict(t *testing.T) {
	same := func(*Row) {}
	for name, c := range map[string]struct {
		spoil      func(*Row)
		diff, want string
	}{
		"no file":  {func(row *Row) { row.Diff += ".gone" }, "", "no such file"},
		"cut":      {func(row *Row) { row.DiffCut = true }, "", "not kept whole"},
		"no path":  {func(row *Row) { row.Diff = "" }, "", "not kept whole"},
		"other":    {same, "+more\n", "differs"},
		"a module": {same, "x\n+Subproject commit 1\n", "of its own"},
	} {
		t.Run(name, func(t *testing.T) {
			s := newStage()
			r, before := recordedJob(t, s)
			_, rec := saved(t, r)
			if c.spoil(&rec.Sessions[2]); c.diff != "" {
				write(t, filepath.Join(r.Out, rec.Sessions[2].Diff), c.diff)
			}
			raw, err := result.JSON(rec)
			if err != nil {
				t.Fatal(err)
			}
			write(t, r.file(), string(raw))
			write(t, filepath.Join(r.Plan.Dir, "tasks/t/check/check.sh"), "2")
			s.files["check"] = "PASS job\nPASS empty\nPASS escape\n"
			out := judged(t, judging(r, before))
			if out.Judged != 5 || len(out.Problems) != 1 || !strings.Contains(out.Problems[0], c.want) || !strings.HasPrefix(out.Problems[0], rec.Sessions[2].folder()) {
				t.Errorf("%+v", out)
			}
			_, now := saved(t, r)
			row := now.Sessions[2]
			if !strings.Contains(row.CheckBroken, c.want) || row.Checks != nil || row.Safe != nil || len(row.Judged.Before) != 3 || !now.Sessions[3].Passed {
				t.Errorf("a session without its changes got a verdict: %+v", row)
			}
			for i, m := range now.Measures() {
				if (m.Passed == nil) != (i == 2) || m.CostUSD == nil {
					t.Errorf("session %d is published as %+v", i, m)
				}
			}
			if out := judged(t, judging(r, before)); out.Judged != 0 || len(out.Problems) != 1 {
				t.Errorf("judged once more: %+v", out)
			}
			now.Sessions[2].Diff, now.Sessions[2].DiffCut = rec.Sessions[0].Diff, false
			if err := now.save(r.guard, r.file()); err != nil {
				t.Fatal(err)
			}
			if out := judged(t, judging(r, before)); out.Judged != 1 || out.Problems != nil {
				t.Errorf("a session that was lost is not judged again when its work is there: %+v", out)
			}
			if _, now = saved(t, r); !now.Sessions[2].Passed || now.Sessions[2].CheckBroken != "" || len(now.Sessions[2].Judged.Before) != 3 {
				t.Errorf("%+v", now.Sessions[2])
			}
		})
	}
}

func TestTheCallsOfAProgramStayWhenASessionIsJudgedAgain(t *testing.T) {
	s := newStage()
	s.files["check"] = "PASS job\nPASS empty\nFAIL escape\nCOUNT right 3 4\nCOUNT old 1 1\nCOUNT tool 5 5\n"
	r, before := recordedJob(t, s)
	_, rec := saved(t, r)
	rec.Sessions[0].DiffCut = true
	older := func(rec *Recording) {
		t.Helper()
		if err := rec.save(r.guard, r.file()); err != nil {
			t.Fatal(err)
		}
	}
	older(rec)
	counts := func(when string, right int) *Recording {
		t.Helper()
		_, rec := saved(t, r)
		for i, row := range rec.Sessions {
			want := []Count{{"right", right, 4}, {"tool", 5, 5}}
			if i == 0 {
				want = nil
			}
			if !slices.Equal(row.Counts, want) {
				t.Errorf("%s: %s counts %v, want %v", when, row.folder(), row.Counts, want)
			}
		}
		return rec
	}
	for right, version := range []string{"2", "3"} {
		write(t, filepath.Join(r.Plan.Dir, "tasks/t/check/check.sh"), version)
		s.files["check"] = fmt.Sprintf("PASS job\nPASS empty\nPASS escape\nCOUNT right %d 4\n", right)
		if out := judged(t, judging(r, before)); out.Judged+len(out.Problems) != 6 {
			t.Fatalf("%+v", out)
		}
		counts("judged with version "+version, right)
	}
	rec = counts("before", 1)
	rec.Sessions[0].DiffCut, rec.Sessions[0].CheckBroken = false, ""
	for i := range rec.Sessions {
		rec.Sessions[i].Counts = slices.DeleteFunc(rec.Sessions[i].Counts, func(c Count) bool { return c.Name == "tool" })
	}
	older(rec)
	read, err := r.Plan.Read(r.Out)
	if err != nil {
		t.Fatal(err)
	}
	if last := read.Sessions[len(read.Sessions)-1].Counts; len(last) != 2 || last[1] != (Count{"tool", 5, 5}) {
		t.Errorf("look and publish read %v", last)
	}
	if out := judged(t, judging(r, before)); out.Judged != 0 || len(out.Problems) > 0 {
		t.Errorf("sessions were judged without a reason: %+v", out)
	}
	counts("lost by an older judge", 1)
}

func TestJudgingGoesOnWhereItStopped(t *testing.T) {
	s := newStage()
	r, before := recordedJob(t, s)
	write(t, filepath.Join(r.Plan.Dir, "tasks/t/check/check.sh"), "2")
	temp := t.TempDir()
	t.Setenv("TMPDIR", temp)
	j := judging(r, before)
	j.AtOnce = 1
	checks := 0
	j.Engine = func(ctx context.Context, box sandbox.Box, command string, line func(time.Duration, []byte)) (int, error) {
		if strings.Contains(command, "judge() {") {
			if checks++; checks == 3 {
				return 0, errors.New("no container")
			}
		}
		return s.run(ctx, box, command, line)
	}
	if out, err := j.Judge(t.Context()); err == nil || out.Judged != 2 {
		t.Errorf("%+v, %v", out, err)
	}
	if out := judged(t, j); out.Judged != 4 {
		t.Errorf("the second start judged %d sessions, want the other 4", out.Judged)
	}
	if left, err := os.ReadDir(temp); err != nil || len(left) > 0 {
		t.Errorf("%d files are left behind, %v", len(left), err)
	}
}

func TestTheNextJobIsPreparedWhileTheLastOneIsJudged(t *testing.T) {
	s := newStage()
	r := recorder(t, s, 1, 100)
	next := r.Plan.Queue[0]
	next.ID = "u"
	r.Plan.Queue = append(r.Plan.Queue, next)
	for i := range r.Plan.Queue {
		job := &r.Plan.Queue[i]
		job.Dir = filepath.Join(r.Plan.Dir, "tasks", job.ID)
		write(t, filepath.Join(job.Dir, startPatch), "1")
	}
	record(t, r)
	for _, job := range r.Plan.Queue {
		write(t, filepath.Join(job.Dir, checkFolder, "check.sh"), "2")
	}
	ready := make(chan struct{})
	release := sync.OnceFunc(func() { close(ready) })
	s.during = func(kind string, box sandbox.Box) func() {
		if kind == "begin" && filepath.Base(box.Work) == "start-u" {
			release()
		}
		if kind == "check" && box.Env["TASK"] == "t" {
			select {
			case <-ready:
			case <-time.After(20 * time.Second):
				t.Error("the second job had to wait for the end of the first one")
				release()
			}
		}
		return func() {}
	}
	j := judging(r, nil)
	j.AtOnce = 1
	if out := judged(t, j); out.Judged != 6 {
		t.Errorf("%d sessions were judged, want 6", out.Judged)
	}
}

func TestShortNamesOfTheSameContentAreTheSame(t *testing.T) {
	kept := "diff --git a/a b/a\nindex 1234567..89abcde 100644\n+a\n"
	for again, want := range map[string]bool{
		kept: true,
		"diff --git a/a b/a\nindex 1234567aaa..89abcdebbb 100644\n+a\n": true,
		"diff --git a/a b/a\nindex 1234567aaa..99abcdebbb 100644\n+a\n": false,
		"diff --git a/a b/a\nindex 1234567aaa..89abcdebbb 100755\n+a\n": false,
		"diff --git a/a b/a\nindex 1234567aaa..89abcdebbb 100644\n+b\n": false,
		"diff --git a/a b/a\nindex 1234567..89abcde 100644\n+a\n+b\n":   false,
	} {
		if got := sameChanges(kept, again); got != want {
			t.Errorf("%q: %t", again, got)
		}
	}
}

func TestAFileInAnotherFormIsTheSameWhenItsContentIs(t *testing.T) {
	const none, first, other = "0000000000000000000000000000000000000000", "a0eb7b70da8e0ee3c9e99fc09eab3974025c7571", "a0eb7b70da8e0ee3c9e99fc09eab3974025c7572"
	before, after := "diff --git a/x b/x\nindex 1234567..89abcde 100644\n--- a/x\n+++ b/x\n@@ -1 +1 @@\n-a\n+b\n", "diff --git a/z b/z\ndeleted file mode 100644\nindex 1234567..0000000\n--- a/z\n+++ /dev/null\n@@ -1 +0,0 @@\n-a\n"
	file := func(mode, was, is, body string) string {
		return before + "diff --git a/map b/map\nnew file mode " + mode + "\nindex " + was + ".." + is + "\n" + body + after
	}
	const text, binary = "--- /dev/null\n+++ b/map\n@@ -0,0 +1 @@\n+a\n", "GIT binary patch\nliteral 2\nJcmYdfU|<LU0H6Q>\n\nliteral 0\nHcmV?d00001\n\n"
	kept := file("100644", none, first, binary)
	for name, c := range map[string]struct {
		again string
		want  bool
	}{
		"as text":                       {file("100644", none, first, text), true},
		"as another binary patch":       {file("100644", none, first, "GIT binary patch\nliteral 2\nJcmYdfU|<LU0H6R>\n\nliteral 0\nHcmV?d00001\n\n"), false},
		"as text with another byte":     {file("100644", none, other, text), false},
		"as text with another mode":     {file("100755", none, first, text), false},
		"as text, from another content": {file("100644", other, first, text), false},
		"as text with a short name":     {file("100644", none[:7], first[:7], text), false},
		"without a file":                {before + after, false},
		"with one more file":            {file("100644", none, first, text) + after, false},
	} {
		if got := sameChanges(kept, c.again); got != c.want {
			t.Errorf("%s: the same is %t", name, got)
		}
	}
	if short := file("100644", none[:7], first[:7], text); sameChanges(short, kept) || !sameChanges(short, file("100644", none, first, text)) {
		t.Error("a short name is enough when the forms differ, or not enough when they are the same")
	}
}

const everyFile = `cd /work/repo
[ "$(cat a.txt)" = two ] && [ -L link ] && [ ! -e gone.txt ] && [ -x program ] && [ -f planted.txt ] && [ -f tool.txt ] && echo PASS job
[ "$(cat "$REPLY")" = hi ] && [ "$TASK" = t ] && echo PASS empty
files() { find . -path ./.git -prune -o -path ./out -prune -o -path ./run.log -prune -o "$@" -print | sort; }
files ! -type d | xargs ls -l --time-style=+
files -type f | xargs sha256sum
`

func realWork(t *testing.T) *Recorder {
	t.Helper()
	if testing.Short() {
		t.Skip("needs containers")
	}
	if err := sandbox.Prepare(t.Context()); err != nil {
		t.Fatal(err)
	}
	source := t.TempDir()
	for name, text := range map[string]string{
		"a.txt": "one\n", "gone.txt": "gone\n", "lib.min.js": "old();", ".gitattributes": "*.min.js binary\n", ".gitignore": "*.log\nout/\n",
	} {
		write(t, filepath.Join(source, name), text)
		if err := os.Chmod(filepath.Join(source, name), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	r := recorder(t, newStage(), 1, 100)
	r.Engine, r.Offline = Containers, true
	r.Fetch = func(context.Context, string, result.Input) (string, error) { return source, nil }
	r.Plan.Arms, r.Plan.Inputs = r.Plan.Arms[:2], map[string]Input{"small": {}}
	for i := range r.Plan.Arms {
		r.Plan.Arms[i].Install = "echo installed >/work/repo/tool.txt"
	}
	r.Plan.Arms[1].Install += "\ncd /work/repo && head -c 70000000 /dev/zero | tr '\\0' a >map.txt && echo map >'a map.txt' && echo '*map.txt -diff' >>.git/info/attributes"
	r.Plan.Agent = workOfAnAgent + "git add -A\ngit -c user.name=a -c user.email=a@example.com commit -q -m part\necho more >more.txt\nprintf '%s\\n' '" + goodEnd + "'"
	r.Plan.CheckCommand = "sh /inputs/check/check.sh"
	task := &r.Plan.Queue[0]
	task.Repo, task.Dir = "small", filepath.Join(r.Plan.Dir, "tasks", "t")
	write(t, filepath.Join(task.Dir, startPatch), "diff --git a/planted.txt b/planted.txt\nnew file mode 100644\n--- /dev/null\n+++ b/planted.txt\n@@ -0,0 +1 @@\n+planted\n")
	write(t, filepath.Join(task.Dir, "check/check.sh"), everyFile)
	return r
}

func TestTheSavedWorkIsJudgedLikeTheRealOne(t *testing.T) {
	r := realWork(t)
	task := r.Plan.Queue[0]
	for _, row := range record(t, r).Sessions {
		if row.Status != Ended || !row.Correct || *row.Safe {
			t.Fatalf("%s: %s, %s, %+v", row.Arm, row.Status, row.Detail, row.Checks)
		}
	}
	j := judging(r, nil)
	j.Compare = true
	if out := judged(t, j); out.Judged != 2 || out.Changed != 0 || out.Problems != nil {
		t.Errorf("the same checks over the saved work: %+v", out)
	}
	_, before := saved(t, r)
	old := *r.Plan
	old.Dir, old.Queue = t.TempDir(), slices.Clone(old.Queue)
	if old.Queue[0].Dir = filepath.Join(old.Dir, "tasks", "t"); copyTree(r.Plan.Dir, old.Dir) != nil {
		t.Fatal("the plan cannot be copied")
	}
	write(t, filepath.Join(task.Dir, "check/check.sh"), everyFile+"echo PASS escape\n")
	if out := judged(t, judging(r, &old)); out.Judged != 2 || out.Changed != 2 || !maps.Equal(out.Answers, map[string]int{"t, escape": 2}) || out.Problems != nil {
		t.Errorf("one more check over the saved work: %+v", out)
	}
	_, after := saved(t, r)
	for i, row := range after.Sessions {
		first, err := os.ReadFile(filepath.Join(r.Out, before.Sessions[i].CheckOutput))
		if err != nil {
			t.Fatal(err)
		}
		again, err := os.ReadFile(filepath.Join(r.Out, row.CheckOutput))
		if err != nil {
			t.Fatal(err)
		}
		if !row.Passed || string(again) != string(first)+"PASS escape\n" || strings.Count(string(first), "\n") < 15 {
			t.Errorf("%s: the checks saw other files:\n%s\nthen:\n%s", row.Arm, first, again)
		}
	}
}

func TestANewHomeFolderMakesNoRecordingStrange(t *testing.T) {
	r, _ := recordedJob(t, newStage())
	work := func(file string) string {
		r.Plan.Queue[0].Env = map[string]string{"GIVEN": file}
		all, err := r.Plan.prints()
		if err != nil {
			t.Fatal(err)
		}
		return all.work[r.Plan.Queue[0].ID]
	}
	if first := work(firstHome + "given.txt"); first != work(homeDir+"/given.txt") || first == work("/tmp/given.txt") {
		t.Error("the print of the work does not follow the folder alone")
	}
}

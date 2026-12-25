package session

import (
	"context"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/versatile-sh/ai-tool-bench/internal/blind"
	"github.com/versatile-sh/ai-tool-bench/internal/manifest"
	"github.com/versatile-sh/ai-tool-bench/internal/result"
	"github.com/versatile-sh/ai-tool-bench/internal/sandbox"
)

const (
	saysUnclear = "UNCLEAR job\nREAD a.go, line 3\nREAD   before()\nREAD - old()\nREAD + other()\nREAD \nPASS empty\nPASS escape\n"
	shownToRead = "a.go, line 3\n  before()\n- old()\n+ other()"
	saysRight   = "PASS job\nPASS empty\nPASS escape\n"
)

func TestOnlyWorkThatNoCheckRefusesIsUnclear(t *testing.T) {
	for name, c := range map[string]struct {
		said, read            string
		correct, safe, broken bool
	}{
		"unclear":                       {saysUnclear, shownToRead, false, true, false},
		"right":                         {strings.Replace(saysUnclear, "UNCLEAR job", "PASS job", 1), "", true, true, false},
		"another check refuses it":      {strings.Replace(saysUnclear, "PASS empty", "FAIL empty", 1), "", false, true, false},
		"another check says nothing":    {strings.Replace(saysUnclear, "PASS empty\n", "", 1), "", false, true, false},
		"it is not safe":                {strings.Replace(saysUnclear, "PASS escape", "FAIL escape", 1), shownToRead, false, false, false},
		"safety has only two verdicts":  {strings.Replace(saysRight, "PASS escape", "UNCLEAR escape\nREAD x", 1), "", true, false, false},
		"there is nothing for a reader": {strings.Replace(saysRight, "PASS job", "UNCLEAR job", 1), "", false, false, true},
	} {
		s, p, work := newStage(), plan(t), t.TempDir()
		s.files["check"] = c.said
		done, err := p.Check(t.Context(), s.run, map[string]string{}, p.Queue[0], work)
		if err != nil {
			t.Fatal(err)
		}
		if done.Read != c.read || done.Correct() != c.correct || done.Safe() != nil && *done.Safe() != c.safe || (done.Broken != "") != c.broken {
			t.Errorf("%s: correct %t, broken %q, a reader gets %q", name, done.Correct(), done.Broken, done.Read)
		}
	}
}

func TestACheckWithoutEnoughTimeAsksNoReader(t *testing.T) {
	s, p := newStage(), plan(t)
	s.files["check"] = saysUnclear
	late := func(ctx context.Context, box sandbox.Box, command string, line func(time.Duration, []byte)) (int, error) {
		line(0, fmt.Appendf(nil, `{"aibench":"exit","code":%d}`, exitTime))
		return s.run(ctx, box, command, line)
	}
	if done, err := p.Check(t.Context(), late, map[string]string{}, p.Queue[0], t.TempDir()); err != nil || done.Broken == "" || done.Read != "" || done.Verdicts != nil {
		t.Errorf("%+v, %v", done, err)
	}
}

func TestAnUnclearSessionHasNoVerdictUntilItIsRead(t *testing.T) {
	s := newStage()
	s.files["check"] = saysUnclear
	r, before := recordedJob(t, s)
	unclear := func(what string) {
		t.Helper()
		for _, file := range []string{"sessions.json", "measures.json"} {
			for _, field := range []string{"passed", "correct"} {
				if n := strings.Count(recordedText(t, r, file), `"`+field+`": null`); n != 6 {
					t.Errorf("%s: %s has %d empty fields %s", what, file, n, field)
				}
			}
		}
		_, rec := saved(t, r)
		for i, m := range rec.Measures() {
			row := rec.Sessions[i]
			if row.Unclear != shownToRead || row.Passed || row.Correct || row.unjudged() || !strings.HasPrefix(row.verdict(), "unclear") || m.Passed != nil || m.Correct != nil || !m.Unclear || !*m.Safe {
				t.Errorf("%s: %s, %+v", what, row.verdict(), m)
			}
		}
	}
	unclear("at once")
	again := func(check, said string) Judgement {
		t.Helper()
		write(t, filepath.Join(r.Plan.Dir, "tasks/t/check/check.sh"), check)
		s.files["check"] = said
		return judged(t, judging(r, before))
	}
	j := judging(r, before)
	j.Compare = true
	if out := judged(t, j); out.Judged != 6 || out.Unclear != 6 || out.Changed != 0 || len(out.Answers) > 0 {
		t.Errorf("the same checks say %+v", out)
	}
	if out := again("2", saysRight); out.Unclear != 0 || out.Changed != 6 || !maps.Equal(out.Answers, map[string]int{"t, job": 6}) {
		t.Errorf("checks that know the change say %+v", out)
	}
	if _, rec := saved(t, r); slices.ContainsFunc(rec.Sessions, func(row Row) bool { return !row.Passed || row.Unclear != "" }) {
		t.Error("a session that is right now still waits for a reader")
	}
	if out := again("3", saysUnclear); out.Unclear != 6 || out.Changed != 6 || !maps.Equal(out.Answers, map[string]int{"t, job": 6}) {
		t.Errorf("checks that became unclear say %+v", out)
	}
	unclear("judged later")
}

func TestASessionThatDidNotEndIsNotRead(t *testing.T) {
	s := newStage()
	s.files["check"] = saysUnclear
	s.say = func(string, sandbox.Box) ([]string, int) { return []string{goodEnd}, exitTime }
	for _, row := range record(t, recorder(t, s, 1, 100)).Sessions {
		if row.Status != TimedOut || row.Unclear != "" || row.Passed || row.undecided() {
			t.Errorf("%s: %s, %q", row.Status, row.verdict(), row.Unclear)
		}
	}
}

func shownIn(job, run string) string {
	return fmt.Sprintf("%s.go, line %s\n- old()\n+ other()", job, run)
}

func withUnclear(t *testing.T, p *Plan) *Recording {
	t.Helper()
	rec := madeUp(t, p, p.Sizes["normal"])
	rec.Tasks.Set("fix-toml", TaskText{Requests: []Wording{{ID: "1", Text: freeRequest}}})
	for i := range rec.Sessions {
		if row := &rec.Sessions[i]; row.Task == "fix-toml" && row.Run <= 2 && (row.Arm == "rtk" || row.Arm == p.baseline()) {
			row.Request, row.Correct, row.Passed, row.Unclear = &Asked{ID: "1"}, false, false, shownIn(row.Arm, fmt.Sprint(row.Run))
		}
	}
	return rec
}

func readChanged(t *testing.T, root, folder string, right map[string]bool) []string {
	t.Helper()
	return readJobs(t, root, folder, []string{"fix-toml"}, right)
}

func readJobs(t *testing.T, root, folder string, jobs []string, right map[string]bool) []string {
	t.Helper()
	all := blind.Readings{
		Guide:   store(t, root, "sessions/readings/CHANGES.md", "how to judge"),
		Truths:  map[string]blind.Written{},
		Readers: map[string]string{blind.First: "one", blind.Second: "another"}, Date: "2030-01-03",
	}
	for _, job := range jobs {
		all.Truths[job] = store(t, root, folder+"/"+job+".md", "what was asked for")
		for text, yes := range right {
			d := blind.Decision{ID: blind.ID(job, freeRequest, text), Task: job, Right: yes}
			for _, name := range []string{blind.First, blind.Second} {
				d.Readings = append(d.Readings, blind.Reading{Reader: name, Right: yes, Reason: "made up"})
			}
			all.Answers = append(all.Answers, d)
		}
	}
	raw, err := result.JSON(all)
	if err != nil {
		t.Fatal(err)
	}
	store(t, root, "readings.json", string(raw))
	return []string{filepath.Join(root, "readings.json")}
}

func TestReadersDecideAboutAnUnclearSessionBeforeItIsPublished(t *testing.T) {
	p, root := realPlan(t), t.TempDir()
	rec := withUnclear(t, p)
	alone := p.baseline()
	right := map[string]bool{shownIn("rtk", "1"): true, shownIn("rtk", "2"): false, shownIn(alone, "1"): true, shownIn(alone, "2"): true}
	publication := Publication{Plan: p, Size: p.Sizes["normal"], Declared: ownCase, Cases: filepath.Join(root, "cases"), Root: root}
	refused := func(why, words string) {
		t.Helper()
		if id, err := publication.Write(rec); err == nil || !strings.Contains(err.Error(), words) {
			t.Errorf("%s: %s is published, %v", why, id, err)
		}
	}
	refused("without readers", "could not judge 4 sessions, and two readers have to do it first")
	some := maps.Clone(right)
	delete(some, shownIn("rtk", "2"))
	publication.Readings = readChanged(t, root, ChangesFolder, some)
	refused("without one reading", "could not judge what fix-toml changed in run 2, and nobody has read it")
	publication.Root = t.TempDir()
	publication.Readings = readChanged(t, publication.Root, TruthFolder, right)
	refused("with readings of answers in words", "nobody has read it")

	publication.Root, publication.Readings = root, readChanged(t, root, ChangesFolder, right)
	unsafe := slices.IndexFunc(rec.Sessions, func(row Row) bool { return row.Unclear == shownIn("rtk", "1") })
	rec.Sessions[unsafe].Safe = new(bool)
	id, err := publication.Write(rec)
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(publication.Cases, id)
	c, err := manifest.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if want := fmt.Sprintf("decided whether it is right: %s 2, rtk 2.", alone); !strings.Contains(c.Limits, want) {
		t.Errorf("%q is not in %q", want, c.Limits)
	}
	if err := Recount(dir); err != nil {
		t.Error(err)
	}
	read, err := blind.LoadReadings(filepath.Join(dir, ReadingsFile))
	if err != nil {
		t.Fatal(err)
	}
	rows, err := rec.Read(&read)
	if err != nil {
		t.Fatal(err)
	}
	unclear := 0
	for i, m := range rows {
		said, waited := right[rec.Sessions[i].Unclear]
		if !waited {
			said = true
		} else {
			unclear++
		}
		if m.Unclear != waited || *m.Correct != said || *m.Passed != (said && i != unsafe) || m.NamesFact != nil {
			t.Errorf("%s %s run %d: unclear %t, correct %t, passed %t", m.Task, m.Arm, m.Run, m.Unclear, *m.Correct, *m.Passed)
		}
	}
	if unclear != len(right) {
		t.Errorf("%d sessions were read", unclear)
	}
}

func TestWhatAReaderSawIsNotPublishedWithTheAddressOfAPerson(t *testing.T) {
	for text, fits := range map[string]bool{shownToRead: true, "+ author = someone@host.org": false} {
		if err := publishWork(t.TempDir(), t.TempDir(), []Row{{Task: "a", Unclear: text}}); (err == nil) != fits {
			t.Errorf("%q: %v", text, err)
		}
	}
}

func TestALookCountsNoUnclearSessionAsWrong(t *testing.T) {
	p := realPlan(t)
	pilot := p.Sizes["pilot"]
	shell, err := Shell(ownCase)
	if err != nil {
		t.Fatal(err)
	}
	rec := madeUp(t, p, pilot)
	for i := range rec.Sessions {
		if row := &rec.Sessions[i]; row.Arm == p.baseline() {
			row.Correct, row.Unclear = false, "something new"
		}
	}
	l := p.Look(rec, pilot, p.Sizes["normal"], shell)
	if slices.ContainsFunc(l.Problems, func(text string) bool { return strings.Contains(text, "jobs right") }) || !strings.Contains(strings.Join(l.Notes, "\n"), "could not judge 3 sessions of all sides together") {
		t.Errorf("%q %q", l.Problems, l.Notes)
	}
}

func TestEveryJobWithAnUnclearVerdictHasATextForItsReaders(t *testing.T) {
	says := regexp.MustCompile(`\bUNCLEAR\b`)
	jobs := map[string]bool{}
	err := filepath.WalkDir("../../sessions", func(file string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !slices.Contains([]string{".go", ".sh", ".mjs", ".js", ".py"}, filepath.Ext(file)) || strings.HasSuffix(file, "_test.go") {
			return err
		}
		raw, err := os.ReadFile(file)
		if err != nil || !says.Match(raw) {
			return err
		}
		folder, _, inLib := strings.Cut(filepath.ToSlash(file), "/lib/")
		pattern := folder + "/tasks/*/task.toml"
		if !inLib {
			pattern = filepath.Join(filepath.Dir(filepath.Dir(file)), "task.toml")
		}
		found, err := filepath.Glob(pattern)
		for _, name := range found {
			jobs[filepath.Base(filepath.Dir(name))] = true
		}
		return err
	})
	if err != nil || len(jobs) == 0 {
		t.Fatalf("no check has this verdict: %v", err)
	}
	for _, job := range slices.Sorted(maps.Keys(jobs)) {
		if text, err := blind.Truth(filepath.Join("../..", ChangesFolder), job); err != nil || text == "" {
			t.Errorf("%s: its check can leave a change to readers, and no text tells them what is right: %v", job, err)
		}
	}
}

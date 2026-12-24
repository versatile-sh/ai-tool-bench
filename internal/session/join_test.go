package session

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

const jobFile = `id = "%s"
group = "g"
prompt = "do %[1]s"
repo = "%[2]s"

[checks]
works = ["job"]
careful = ["empty"]
safe = ["escape"]
`

func planOf(t *testing.T, jobs, withdrawn []string) *Plan {
	t.Helper()
	p := plan(t)
	p.Tasks = "reading/tasks"
	p.Inputs = map[string]Input{"same": {Kind: "file", SHA256: "1"}, "data": {Kind: "file", SHA256: jobs[0]}}
	write(t, filepath.Join(p.Dir, "reading/withdrawn/inputs.toml"), "[inputs.data]\nkind = \"file\"\nsha256 = \"gone\"\n")
	for folder, names := range map[string][]string{"tasks": jobs, "withdrawn": withdrawn} {
		for _, name := range names {
			repo := map[bool]string{true: "same", false: "data"}[name == "stay"]
			write(t, filepath.Join(p.Dir, "reading", folder, name, "task.toml"), fmt.Sprintf(jobFile, name, repo))
			write(t, filepath.Join(p.Dir, "reading", folder, name, "check", "check.sh"), "1")
		}
	}
	p.Queue, p.Sizes = nil, map[string]Size{"normal": {Runs: 2, MaxTotalUSD: 1}, "final": {Runs: 4, MaxTotalUSD: 1}}
	if err := p.loadTasks(p.Tasks); err != nil {
		t.Fatal(err)
	}
	return p
}

func firstPrints(t *testing.T, r *Recorder) {
	t.Helper()
	_, rec := saved(t, r)
	for i := range rec.Sessions {
		rec.Sessions[i].WorkSettings, rec.Sessions[i].CheckSettings = "", ""
	}
	raw, err := result.JSON(rec)
	if err != nil {
		t.Fatal(err)
	}
	write(t, r.file(), string(raw))
}

func twoRecordings(t *testing.T) (first, second *Recorder) {
	t.Helper()
	first, second = recorder(t, newStage(), 2, 100), recorder(t, newStage(), 2, 100)
	first.Plan, second.Plan = planOf(t, []string{"gone", "stay"}, nil), planOf(t, []string{"more", "stay"}, []string{"gone"})
	second.Size.Tasks = []string{"more"}
	empty := t.TempDir()
	first.Fetch = func(context.Context, string, result.Input) (string, error) { return empty, nil }
	second.Fetch = first.Fetch
	write(t, filepath.Join(second.Plan.Dir, "reading/tasks/stay/proof.json"), "a new file changes the print of everything")
	record(t, first)
	record(t, second)
	firstPrints(t, first)
	return first, second
}

func joining(t *testing.T, first, second *Recorder) *Joining {
	t.Helper()
	return &Joining{Recorder: Recorder{Plan: second.Plan, Out: filepath.Join(t.TempDir(), "joined"), Lookup: lookup}, Recorded: first.Plan, From: []string{first.Out, second.Out}}
}

func files(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(dir, func(path string, entry os.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		raw, err := os.ReadFile(path)
		name, _ := filepath.Rel(dir, path)
		out[name] = string(raw)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestTwoStatesOfAPlanBecomeOneRecording(t *testing.T) {
	for name, changed := range map[string]bool{"the same checks": false, "a changed check": true} {
		t.Run(name, func(t *testing.T) {
			first, second := twoRecordings(t)
			if changed {
				write(t, filepath.Join(second.Plan.Dir, "reading/tasks/stay/check/check.sh"), "2")
			}
			before := []map[string]string{files(t, first.Out), files(t, second.Out)}
			j := joining(t, first, second)
			out, err := j.Join()
			if err != nil {
				t.Fatal(err)
			}
			if out.Sessions != 12 || out.Unjudged != map[bool]int{true: 6}[changed] || !maps.Equal(out.Withdrawn, map[string]int{"gone": 6}) {
				t.Errorf("%+v", out)
			}
			if !reflect.DeepEqual(before, []map[string]string{files(t, first.Out), files(t, second.Out)}) {
				t.Error("a recording changed while it was joined")
			}
			if changed {
				if _, err := second.Plan.Read(j.Out); err == nil || !strings.Contains(err.Error(), "sessions judge") {
					t.Errorf("the verdicts of older checks were read: %v", err)
				}
				return
			}
			rec, err := second.Plan.Read(j.Out)
			if err != nil {
				t.Fatal(err)
			}
			_, one := saved(t, first)
			_, two := saved(t, second)
			want := slices.DeleteFunc(slices.Concat(one.Measures(), two.Measures()), func(m Measures) bool { return m.Task == "gone" })
			_, all := saved(t, &j.Recorder)
			if !reflect.DeepEqual(all.Measures(), want) || len(rec.Comparable()) != 12 {
				t.Error("a number changed while the recordings were joined")
			}
			if len(rec.Starts) != 2 || !slices.Equal(rec.Tasks.Keys(), []string{"more", "stay"}) || rec.SignIn != one.SignIn {
				t.Errorf("starts %v, jobs %v, sign-in %s", rec.Starts, rec.Tasks.Keys(), rec.SignIn)
			}
			kept := files(t, j.Out)
			for i := range rec.Sessions {
				row := &rec.Sessions[i]
				from := map[string]int{"stay": 0, "more": 1}[row.Task]
				if row.Start != from+1 {
					t.Errorf("%s belongs to start %d", row.folder(), row.Start)
				}
				for _, file := range []string{row.Stream, row.Diff, row.CheckOutput} {
					if text, there := kept[file]; !there || text != before[from][file] {
						t.Errorf("%s is missing or another one", file)
					}
				}
			}
		})
	}
}

func TestAJoinedRecordingHasOnlySessionsOfItsPlan(t *testing.T) {
	change := func(r *Recorder, one func(*Recording)) {
		_, rec := saved(t, r)
		one(rec)
		raw, err := result.JSON(rec)
		if err != nil {
			t.Fatal(err)
		}
		write(t, r.file(), string(raw))
	}
	for name, c := range map[string]struct {
		spoil func(j *Joining, first, second *Recorder)
		want  string
	}{
		"a job that nobody withdrew": {func(j *Joining, _, _ *Recorder) { j.Plan.Tasks = "tasks" }, "says that it was withdrawn"},
		"an older side":              {func(j *Joining, _, _ *Recorder) { j.Plan.Arms[1].Flags = "--more" }, "more than the checks of the job stay changed"},
		"no commit":                  {func(j *Joining, _, _ *Recorder) { j.Recorded = nil }, "--recorded"},
		"a run twice":                {func(j *Joining, _, second *Recorder) { j.From = append(j.From, second.Out) }, "run 1 of the job more is in another folder too"},
		"another model":              {func(j *Joining, _, _ *Recorder) { j.Plan.Model = "n" }, "not the part"},
		"another sign-in":            {func(_ *Joining, _, second *Recorder) { change(second, func(r *Recording) { r.SignIn = withKey }) }, "with the sign-in api-key"},
		"another version": {func(_ *Joining, first, second *Recorder) {
			change(first, func(r *Recording) { r.Versions.Set("agent", "1") })
			change(second, func(r *Recording) { r.Versions.Set("agent", "2") })
		}, `the version of agent is "2", and "1"`},
		"other processors": {func(j *Joining, _, second *Recorder) {
			now, err := j.Plan.prints()
			if err != nil {
				t.Fatal(err)
			}
			change(second, func(r *Recording) {
				for i := range r.Sessions {
					row := &r.Sessions[i]
					row.Task, row.Run, row.Processors = "stay", row.Run+2, 1
					row.print(now)
				}
			})
		}, "the job stay had another number of processors"},
		"no recording": {func(j *Joining, _, _ *Recorder) { j.From[1] = t.TempDir() }, "no such file"},
		"an old folder": {func(j *Joining, _, _ *Recorder) {
			if err := os.Mkdir(j.Out, 0o750); err != nil {
				t.Fatal(err)
			}
		}, "needs a new folder"},
	} {
		t.Run(name, func(t *testing.T) {
			first, second := twoRecordings(t)
			j := joining(t, first, second)
			c.spoil(j, first, second)
			if _, err := j.Join(); err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("%v, want %q", err, c.want)
			}
			if _, err := os.Stat(j.file()); err == nil {
				t.Error("a recording was written")
			}
		})
	}
}

func TestARecordingInWorkIsNotJoined(t *testing.T) {
	first, second := twoRecordings(t)
	release, err := takeFolder(second.Out)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := joining(t, first, second).Join(); !errors.Is(err, ErrTaken) {
		t.Errorf("a recorder still writes into the folder: %v", err)
	}
	if err := release(); err != nil {
		t.Fatal(err)
	}
}

func TestTheFirstPlanOfARecordingHasAPageOfItsOwn(t *testing.T) {
	first, second := twoRecordings(t)
	p := second.Plan
	if err := p.TakeBack(); err != nil {
		t.Fatal(err)
	}
	before := first.Plan
	first.Plan = p
	if out := judged(t, judging(first, before)); out.Judged != 0 {
		t.Errorf("no check changed, and %d sessions were judged again", out.Judged)
	}
	rec, err := p.Read(first.Out)
	if err != nil {
		t.Fatal(err)
	}
	p.OnlyRecorded(rec)
	write(t, filepath.Join(p.Dir, "case.toml"), "id = \"a\"\nexpect_items = 2\n")
	page := Publication{Plan: p, Size: p.Sizes["normal"], Declared: filepath.Join(p.Dir, "case.toml")}
	if done, err := page.Finished(rec); err != nil || !done || p.pairs(page.Size) != 4 {
		t.Errorf("%d pairs, finished %t, %v", p.pairs(page.Size), done, err)
	}
	if p.TakeBack() == nil {
		t.Error("the same jobs were taken back twice")
	}
	if none := planOf(t, []string{"stay"}, nil); none.TakeBack() == nil {
		t.Error("a plan without a withdrawn job took one back")
	}
}

func TestThePageWithTheWithdrawnJobsAsksTheSame(t *testing.T) {
	pages, err := filepath.Glob("../../sessions/*/cases/*-with-withdrawn.toml")
	if err != nil || len(pages) == 0 {
		t.Fatalf("%v, %v", pages, err)
	}
	for _, page := range pages {
		var questions [2][]byte
		for i, file := range []string{page, strings.Replace(page, "-with-withdrawn", "", 1)} {
			raw, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			_, questions[i], _ = bytes.Cut(raw, []byte("[source]"))
			if apart := bytes.Contains(raw, []byte("\napart = \"")); apart != (i == 0) {
				t.Errorf("%s counts nowhere: %t", file, apart)
			}
		}
		if len(questions[0]) == 0 || !bytes.Equal(questions[0], questions[1]) {
			t.Errorf("%s has other sides, questions or numbers than the page that counts", page)
		}
	}
}

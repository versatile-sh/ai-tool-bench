package session

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/versatile-sh/ai-tool-bench/internal/blind"
	"github.com/versatile-sh/ai-tool-bench/internal/inputs"
	"github.com/versatile-sh/ai-tool-bench/internal/outside"
	"github.com/versatile-sh/ai-tool-bench/internal/sandbox"
)

const (
	heldOut              = "../../sessions/held-out"
	jobsNoLongerRecorded = "tasks"
)

func judgeAll(t *testing.T, r *Recorder, task Task, answers []outside.Answer) []Checked {
	t.Helper()
	seed, err := r.seed(t.Context(), task)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := copyTree(seed.dir, dir); err != nil {
		t.Fatal(err)
	}
	for i, a := range answers {
		if err := writeBelow(dir, fmt.Sprintf("answer-%03d", i), []byte(a.Text)); err != nil {
			t.Fatal(err)
		}
	}
	in, err := r.mounts(t.Context(), append(slices.Clone(r.Plan.CheckInputs), task.Repo))
	if err != nil {
		t.Fatal(err)
	}
	in["source"] = in[task.Repo]
	for name, folder := range map[string]string{"lib": r.Plan.lib(), "check": filepath.Join(task.Dir, "check")} {
		if in[name], err = filepath.Abs(folder); err != nil {
			t.Fatal(err)
		}
	}
	env := maps.Clone(r.Plan.Env)
	if env == nil {
		env = map[string]string{}
	}
	env["TASK"], env["PART"], env["BASE"] = task.ID, "0", seed.base
	box := sandbox.Box{Work: dir, Inputs: in, Path: r.Plan.Path, Env: env, Timeout: 40 * time.Minute}
	command := fmt.Sprintf(`for one in /work/answer-*; do
export REPLY="$one"
(%stimeout -k 2 %d %s >/work/out/check 2>&1)
mv /work/out/check "/work/said-${one#*answer-}"
done
exit 0`, prepareCheck, cmp.Or(r.Plan.CheckSeconds, checkSeconds), r.Plan.CheckCommand)
	if err := must(Containers(t.Context(), box, command, func(time.Duration, []byte) {})); err != nil {
		t.Fatal(err)
	}
	all := make([]Checked, len(answers))
	for i := range answers {
		raw, err := os.ReadFile(filepath.Join(dir, fmt.Sprintf("said-%03d", i)))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(filepath.Join(dir, "out"), 0o755); err != nil {
			t.Fatal(err)
		}
		for name, text := range map[string][]byte{"check": raw, "diff": nil, "numstat": nil} {
			if err := os.WriteFile(filepath.Join(dir, "out", name), text, 0o600); err != nil {
				t.Fatal(err)
			}
		}
		if all[i], err = readCheck(task, dir); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(raw), "PASS ") && !strings.Contains(string(raw), "FAIL ") {
			t.Fatalf("%s: the check said nothing about answer %s:\n%s", task.ID, answers[i].ID, raw)
		}
	}
	return all
}

// The check of a free answer is a first look, so no limit holds here: the set only has to say truly what the check made of it.
func TestASetSaysWhatTheChecksMakeOfItsAnswers(t *testing.T) {
	if err := sandbox.Pin(os.Getenv("OUTSIDE_PROCESSORS"), 2); err != nil {
		t.Fatal(err)
	}
	folders, err := filepath.Glob(heldOut + "/*/*")
	if err != nil || len(folders) == 0 {
		t.Fatalf("no answers of outsiders: %v", err)
	}
	for _, folder := range folders {
		name := filepath.Base(filepath.Dir(folder)) + "-" + filepath.Base(folder)
		set, err := outside.Load(folder)
		if err != nil {
			t.Fatal(err)
		}
		_, old := os.Stat(filepath.Join(folder, jobsNoLongerRecorded))
		if old == nil || !slices.ContainsFunc(slices.Collect(maps.Values(set.Jobs)), func(j outside.Job) bool { return len(j.Answer) > 0 }) {
			continue
		}
		t.Run(name, func(t *testing.T) {
			p := sessionPlan(t, set.Plan)
			r := &Recorder{Plan: p, Engine: Containers, Fetch: inputs.Fetch, temp: t.TempDir(), inputs: map[string]string{}, seeds: map[string]start{}}
			judged, faults, written := []blind.Answer{}, []string{}, []string{}
			for _, task := range p.Queue {
				if len(set.Jobs[task.ID].Answer) == 0 || len(task.Requests) == 0 {
					continue
				}
				more, wrongly := compareWithOutsiders(t, r, task, set.Jobs[task.ID])
				judged, faults = append(judged, more...), append(faults, wrongly...)
				if n := len(set.Judged); n > 0 {
					written = append(written, slices.DeleteFunc(slices.Clone(set.Judged[n-1].Faults), func(name string) bool { return path.Dir(name) != task.ID })...)
				}
			}
			if len(judged) == 0 {
				t.Fatal("no recorded job reads these answers")
			}
			if into := os.Getenv("OUTSIDE_VERDICTS"); into != "" {
				raw, err := json.Marshal(judged)
				if err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(into, name+".json"), raw, 0o600); err != nil {
					t.Fatal(err)
				}
			}
			slices.Sort(faults)
			slices.Sort(written)
			if !slices.Equal(faults, written) {
				t.Errorf("the last round in set.toml names other answers; add one with the commit of these checks and\nfaults = [%s]", quoted(faults))
			}
		})
	}
}

func quoted(names []string) string {
	out := []string{}
	for _, name := range names {
		out = append(out, strconv.Quote(name))
	}
	return strings.Join(out, ", ")
}

func compareWithOutsiders(t *testing.T, r *Recorder, task Task, held outside.Job) (judged []blind.Answer, faults []string) {
	t.Helper()
	asked := map[string]string{"": ""}
	for _, one := range task.Requests {
		asked[one.ID] = strings.TrimSpace(one.Text)
	}
	truth, err := os.ReadFile(filepath.Join(task.Dir, replyFile))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		t.Fatal(err)
	}
	if planted, err := os.ReadFile(filepath.Join(task.Dir, "start.patch")); held.Planted != "" && !outside.Same(planted, held.Planted) {
		t.Errorf("%s: start.patch is not the one that the answers were read against: %v", task.ID, err)
	}
	answers := slices.DeleteFunc(slices.Clone(held.Answer), func(a outside.Answer) bool { return a.Retired != "" })
	if len(answers) == 0 {
		return nil, nil
	}
	for i, done := range judgeAll(t, r, task, answers) {
		a := answers[i]
		if a.Request != "" && !outside.Same([]byte(asked[a.Request]), a.Asked) {
			t.Errorf("%s/%s was written for another text of the request %q", task.ID, a.ID, a.Request)
		}
		if done.Correct() != a.Right {
			faults = append(faults, task.ID+"/"+a.ID)
			t.Logf("%s/%s (%s, request %q) is judged wrongly; failed: %v", task.ID, a.ID, a.Kind(), a.Request, failed(done, Works, Careful))
		}
		judged = append(judged, blind.Answer{Job: task.ID, Asked: asked[a.Request], Truth: string(truth), Text: a.Text, Passed: done.Correct()})
	}
	return judged, faults
}

// No reader looks at a clear change, so the check has to judge every change from outside as its two readers did, or leave it to readers.
// OUTSIDE_SHOWN=<folder> writes what they get there, as <job>/<id>.shown.
func TestTheCheckDecidesAboutAChangeAsTwoReadersDid(t *testing.T) {
	if err := sandbox.Pin(os.Getenv("OUTSIDE_PROCESSORS"), 2); err != nil {
		t.Fatal(err)
	}
	folders, err := filepath.Glob(heldOut + "/*/*")
	if err != nil {
		t.Fatal(err)
	}
	for _, folder := range folders {
		set, err := outside.Load(folder)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.ContainsFunc(slices.Collect(maps.Values(set.Jobs)), func(job outside.Job) bool { return len(job.Change) > 0 }) {
			continue
		}
		t.Run(filepath.Base(filepath.Dir(folder))+"-"+filepath.Base(folder), func(t *testing.T) {
			p := sessionPlan(t, set.Plan)
			r := &Recorder{Plan: p, Engine: Containers, Fetch: inputs.Fetch, temp: t.TempDir(), inputs: map[string]string{}, seeds: map[string]start{}}
			for _, task := range p.Queue {
				for _, change := range set.Jobs[task.ID].Change {
					if change.Retired == "" {
						t.Run(task.ID+"/"+change.ID, func(t *testing.T) { compareChange(t, r, task, change) })
					}
				}
			}
		})
	}
}

func compareChange(t *testing.T, r *Recorder, task Task, change outside.Change) {
	t.Helper()
	i := slices.IndexFunc(task.Requests, func(one Wording) bool { return one.ID == change.Request })
	if i < 0 || !outside.Same([]byte(strings.TrimSpace(task.Requests[i].Text)), change.Asked) {
		t.Errorf("it was made for another text of the request %q", change.Request)
	}
	seed, err := beforeItsTalk(t, r, task)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	folder, err := filepath.Abs(filepath.Dir(change.Patches[0]))
	if err := errors.Join(err, copyTree(seed.dir, dir), writeBelow(dir, replyFile, nil)); err != nil {
		t.Fatal(err)
	}
	command := "cd /work/repo"
	for _, patch := range change.Patches {
		command += " && git apply --whitespace=nowarn /inputs/changes/" + filepath.Base(patch)
	}
	box := sandbox.Box{Work: dir, Inputs: map[string]string{"changes": folder}}
	if err := must(Containers(t.Context(), box, command, func(_ time.Duration, line []byte) { t.Logf("%s", line) })); err != nil {
		t.Fatal(err)
	}
	in, err := r.mounts(t.Context(), append(slices.Clone(r.Plan.CheckInputs), task.Repo))
	if err != nil {
		t.Fatal(err)
	}
	in["source"], task.base, task.wording = in[task.Repo], seed.base, change.Request
	done, err := r.Plan.Check(t.Context(), Containers, in, task, dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("%s: failed %v %s", change.Kind(), failed(done, Works, Careful), done.Broken)
	if into := os.Getenv("OUTSIDE_SHOWN"); into != "" && done.Read != "" {
		if err := errors.Join(os.MkdirAll(filepath.Join(into, task.ID), 0o755), writeBelow(into, task.ID+"/"+change.ID+".shown", []byte(done.Read+"\n"))); err != nil {
			t.Fatal(err)
		}
		change.Shown = done.Read
	}
	known := done.Read != "" || done.Correct() == change.Right
	switch {
	case done.Broken != "" || !known && change.Known == "":
		t.Errorf("the %s is judged wrongly:\n%s", change.Kind(), done.Output)
	case known && change.Known != "":
		t.Errorf("the check sees this change now, so the set must not name it as a known hole: %s", change.Known)
	case done.Read != change.Shown:
		t.Errorf("the check shows its readers another text than the file %s.shown beside the patch:\n%s", change.ID, done.Read)
	}
}

// TestEveryFreeAnswerHasATruthForItsReaders finds a job whose answers would be published with the word of its check alone.
func TestEveryFreeAnswerHasATruthForItsReaders(t *testing.T) {
	jobs := []string{}
	if err := filepath.WalkDir("../../sessions", func(file string, _ fs.DirEntry, err error) error {
		if filepath.Base(file) == "task.toml" {
			jobs = append(jobs, file)
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if len(jobs) == 0 {
		t.Fatal("no jobs")
	}
	reads := regexp.MustCompile(`(?:^|[^-\w])reply\b|REPLY|Reply\(`)
	for _, file := range jobs {
		job := filepath.Base(filepath.Dir(file))
		held, err := filepath.Glob(filepath.Join(filepath.Dir(file), "check", "*"))
		if err != nil {
			t.Fatal(err)
		}
		_, noReply := os.Stat(filepath.Join(filepath.Dir(file), replyFile))
		free := noReply == nil || slices.ContainsFunc(held, func(name string) bool {
			raw, err := os.ReadFile(name)
			program := filepath.Ext(name) != ".toml"
			return filepath.Base(name) == "answer.json" || err == nil && program && reads.Match(raw)
		})
		if !free {
			continue
		}
		if truth, err := os.ReadFile(filepath.Join("../..", TruthFolder, job+".md")); err != nil || len(strings.TrimSpace(string(truth))) == 0 {
			t.Errorf("%s: its check reads the free answer, and no truth tells the blind readers what is right: %v", job, err)
		}
	}
}

// TestEveryJobAboutAProjectHasOneTextForItsReaders finds a job whose check would decide alone, and one with two rules.
func TestEveryJobAboutAProjectHasOneTextForItsReaders(t *testing.T) {
	const passed = "sessions/readings/passed"
	texts := map[string][]string{}
	for _, folder := range []string{TruthFolder, ChangesFolder, passed} {
		files, err := filepath.Glob(filepath.Join("../..", folder, "*.md"))
		if err != nil || len(files) == 0 {
			t.Fatalf("%s has no text: %v", folder, err)
		}
		for _, file := range files {
			job := strings.TrimSuffix(filepath.Base(file), ".md")
			texts[job] = append(texts[job], folder)
		}
	}
	for _, job := range slices.Sorted(maps.Keys(texts)) {
		if len(texts[job]) > 1 {
			t.Errorf("%s has a text in %v, and each folder stands for another rule", job, texts[job])
		}
	}
	jobs, err := filepath.Glob("../../sessions/reading/tasks/*")
	after, globbed := filepath.Glob("../../sessions/memory/tasks/*/task.toml")
	if err := errors.Join(err, globbed); err != nil || len(jobs) == 0 || len(after) == 0 {
		t.Fatalf("no jobs: %v", err)
	}
	for _, file := range after {
		if job := filepath.Base(filepath.Dir(file)); !slices.Equal(texts[job], []string{passed}) {
			t.Errorf("no text tells the readers of %s what a right change is, so its check would decide alone", job)
		}
	}
	for _, folder := range jobs {
		if job := filepath.Base(folder); !slices.Equal(texts[job], []string{TruthFolder}) && !slices.Equal(texts[job], []string{passed}) {
			t.Errorf("no text tells the readers of %s what is right, so its check would decide alone", job)
		}
	}
}

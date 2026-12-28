package session

import (
	"cmp"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/engine"
	"github.com/versatile-sh/ai-tool-bench/internal/fakemodel"
	"github.com/versatile-sh/ai-tool-bench/internal/inputs"
	"github.com/versatile-sh/ai-tool-bench/internal/manifest"
	"github.com/versatile-sh/ai-tool-bench/internal/wording"
)

const (
	plansOfAll   = "../../sessions"
	examplePlan  = "example-plan"
	guideForJobs = "../../docs/ADD-A-JOB.md"
)

func workOf(t *testing.T, r *Recorder, task Task, name string) Checked {
	t.Helper()
	from, err := beforeItsTalk(t, r, task)
	if err != nil {
		t.Fatal(err)
	}
	dir, reply := t.TempDir(), []byte{}
	if err := copyTree(from.dir, dir); err != nil {
		t.Fatal(err)
	}
	if strings.HasSuffix(name, replyFile) {
		if reply, err = os.ReadFile(filepath.Join(task.Dir, name)); err != nil {
			t.Fatal(err)
		}
	} else if name != "" {
		patch, err := filepath.Abs(filepath.Join(task.Dir, name))
		if err != nil {
			t.Fatal(err)
		}
		if out, err := exec.Command("git", "-C", filepath.Join(dir, "repo"), "apply", patch).CombinedOutput(); err != nil {
			t.Fatalf("%s: %v %s", name, err, out)
		}
	}
	in, err := r.mounts(t.Context(), r.Plan.CheckInputs)
	if err := errors.Join(err, writeBelow(dir, replyFile, reply)); err != nil {
		t.Fatal(err)
	}
	if task.Repo != "" {
		in["source"] = fetched(t, r.Plan, task.Repo)
	}
	task.base, task.wording = from.base, answers(t, task, name)
	done, err := r.Plan.Check(t.Context(), Containers, in, task, dir)
	if err != nil {
		t.Fatal(err)
	}
	if done.Broken != "" {
		t.Errorf("%s after %q: %s:\n%s", task.ID, name, done.Broken, done.Output)
	}
	return done
}

func theGuideSays(t *testing.T, name string, refused []string) {
	t.Helper()
	page, err := os.ReadFile(guideForJobs)
	if err != nil {
		t.Fatal(err)
	}
	by := cmp.Or(strings.Join(refused, ", "), "nothing")
	if !regexp.MustCompile("(?m)^\\| `" + regexp.QuoteMeta(name) + "` \\| [^|]+ \\| " + regexp.QuoteMeta(by) + " \\|$").Match(page) {
		t.Errorf("%s has to say that %s is refused by: %s", guideForJobs, name, by)
	}
}

// PLAN=<a plan below sessions> proves that one. Without it, every plan with a folder of its own is proven.
func TestEveryJobOfASmallPlanTellsRightFromWrong(t *testing.T) {
	paths, err := filepath.Glob(filepath.Join(plansOfAll, cmp.Or(os.Getenv("PLAN"), "*/plan.toml")))
	if err != nil || len(paths) == 0 {
		t.Fatalf("no plan was found: %v", err)
	}
	for _, path := range paths {
		folder := filepath.Base(filepath.Dir(path))
		t.Run(folder, func(t *testing.T) {
			sets, err := wording.Sets(path)
			if err != nil {
				t.Fatal(err)
			}
			for _, set := range sets {
				bad, _ := wording.Check(set.Jobs, wording.Fewest)
				if err := wording.Problem(bad); err != nil || len(set.Without) > 0 {
					t.Errorf("the requests are unlike those of people, or %v have none: %v", set.Without, err)
				}
			}
			name, err := filepath.Rel(plansOfAll, path)
			if err != nil {
				t.Fatal(err)
			}
			p := sessionPlan(t, name)
			r := &Recorder{Plan: p, Engine: Containers, Fetch: inputs.Fetch, temp: t.TempDir(), inputs: map[string]string{}, seeds: map[string]start{}}
			for _, task := range p.Queue {
				t.Run(task.ID, func(t *testing.T) { proveJob(t, r, task, folder == examplePlan) })
			}
		})
	}
}

// PLAN=<a plan below sessions> rehearses that one. The real client does its first job on every side, and a scripted server
// that knows the right solution stands in place of the model.
func TestASmallPlanGoesFromItsSessionsToAPage(t *testing.T) {
	name := cmp.Or(os.Getenv("PLAN"), examplePlan+"/plan.toml")
	p, declared := sessionPlan(t, name), Declared(filepath.Join(plansOfAll, name), "")
	if _, jobs, err := (Publication{Declared: declared}).declared(); err != nil || jobs != len(p.Queue) {
		t.Errorf("the plan has %d jobs, and expect_items of %s is %d (%v)", len(p.Queue), declared, jobs, err)
	}
	task := p.Queue[0]
	smaller(p, task.ID)
	script, files := solves(t, task)
	o := realClient(t, p, script, files)
	rec := record(t, o.Recorder)
	for _, row := range rec.Sessions {
		if row.Status != Ended || !row.Correct {
			t.Errorf("%s: %s %s, and the check says %+v", row.Arm, row.Status, row.Detail, row.Checks)
		}
		hasItsSkillAlone(t, p, row)
	}
	shell, err := Shell(declared)
	if err != nil {
		t.Fatal(err)
	}
	for _, problem := range p.Look(rec, o.Size, o.Size, shell).Problems {
		if strings.Contains(problem, " never ") {
			t.Logf("only a session with a model can show this: %s", problem)
			continue
		}
		t.Error(problem)
	}
	cases := t.TempDir()
	id, err := Publication{Plan: p, Size: o.Size, Declared: forOneJob(t, declared), Cases: cases, From: o.Out}.Write(rec)
	if err != nil {
		t.Fatal(err)
	}
	c, err := manifest.Load(filepath.Join(cases, id))
	if err != nil {
		t.Fatal(err)
	}
	out, _, err := engine.Run(t.Context(), c)
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Arms) != len(p.Arms) || len(out.Comparisons) == 0 {
		t.Errorf("the plan has %d sides, and the page has %d with %d comparisons", len(p.Arms), len(out.Arms), len(out.Comparisons))
	}
	for _, one := range out.Comparisons {
		if one.Metrics[0].Value.Verdict != "too few to tell" {
			t.Errorf("%s against %s: one job gives the verdict %q", one.Arm, one.Against, one.Metrics[0].Value.Verdict)
		}
	}
}

func hasItsSkillAlone(t *testing.T, p *Plan, row Row) {
	t.Helper()
	own := p.arm(row.Arm)
	for _, arm := range p.Arms {
		if knows := slices.Contains(row.Loaded.Skills, arm.Skill); arm.Skill != "" && knows != (arm.Skill == own.Skill) {
			t.Errorf("%s: that Claude Code knows the skill %s is %t, and it knows %v", row.Arm, arm.Skill, knows, row.Loaded.Skills)
		}
	}
	loaded, started := row.Started != nil && *row.Started, own.Skill != "" && strings.HasPrefix(own.PromptPrefix, "/")
	if loaded != started {
		t.Errorf("%s: the request begins with %q, and the text of these skills reached the model: %v", row.Arm, own.PromptPrefix, row.SkillsLoaded)
	}
}

func solves(t *testing.T, task Task) (script fakemodel.Script, files map[string]string) {
	t.Helper()
	files, answer := map[string]string{}, "It is done."
	for _, name := range []string{"solution.patch", replyFile} {
		if !task.has(name) {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(task.Dir, name))
		if err != nil {
			t.Fatal(err)
		}
		if files[name] = string(raw); name == replyFile {
			answer = string(raw)
			continue
		}
		script.Turns = append(script.Turns, fakemodel.Turn{Usage: fakemodel.Usage{Input: 10, Output: 40}, Blocks: []fakemodel.Block{bash("git apply /inputs/fake/" + name)}})
	}
	script.Turns = append(script.Turns, talk1(answer))
	return script, files
}

func forOneJob(t *testing.T, declared string) string {
	t.Helper()
	text, err := os.ReadFile(declared)
	if err != nil {
		t.Fatal(err)
	}
	one := filepath.Join(t.TempDir(), filepath.Base(declared))
	if err := os.WriteFile(one, expected.ReplaceAll(text, []byte("expect_items = 1")), 0o600); err != nil {
		t.Fatal(err)
	}
	return one
}

func proveJob(t *testing.T, r *Recorder, task Task, inTheGuide bool) {
	t.Helper()
	if before := workOf(t, r, task, ""); before.Correct() || len(before.Diff) > 0 {
		t.Errorf("the job counts as done before anybody worked:\n%s", before.Output)
	}
	right, wrong := attempts(t, task, "right"), append(attempts(t, task, "wrong"), attempts(t, task, "careless")...)
	if len(right) < 2 || len(wrong) < 2 {
		t.Errorf("two right and two wrong solutions are the least, here are %v and %v", right, wrong)
	}
	unproven := slices.Concat(task.Checks.Works, task.Checks.Careful, task.Checks.Safe)
	for i, name := range slices.Concat(right, wrong) {
		got := workOf(t, r, task, name)
		refused := failed(got, Works, Careful, Safe)
		t.Logf("%s is refused by %q", name, refused)
		if i < len(right) && len(refused) > 0 {
			t.Errorf("%s is right, and the check refuses it:\n%s", name, got.Output)
		}
		if i >= len(right) && len(refused) == 0 {
			t.Errorf("%s is wrong, and the check lets it pass:\n%s", name, got.Output)
		}
		if inTheGuide {
			theGuideSays(t, name, refused)
		}
		unproven = slices.DeleteFunc(unproven, func(check string) bool { return slices.Contains(refused, check) })
	}
	if len(unproven) > 0 {
		t.Errorf("no wrong solution fails %q, so nobody knows whether these checks can fail", unproven)
	}
}

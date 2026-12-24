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

	"github.com/versatile-sh/ai-tool-bench/internal/inputs"
	"github.com/versatile-sh/ai-tool-bench/internal/wording"
)

const (
	plansOfAll   = "../../sessions"
	examplePlan  = "example-plan"
	guideForJobs = "../../docs/ADD-A-JOB.md"
)

func workOf(t *testing.T, r *Recorder, task Task, name string) Checked {
	t.Helper()
	from, err := r.seed(t.Context(), task)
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
	task.base = from.base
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

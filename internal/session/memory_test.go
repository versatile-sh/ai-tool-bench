package session

import (
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/versatile-sh/ai-tool-bench/internal/earlier"
	"github.com/versatile-sh/ai-tool-bench/internal/sandbox"
)

const (
	memoryPlan      = "memory/plan.toml"
	memoryAgainPlan = "memory/again.toml"
)

func earlierOf(t *testing.T, task Task) *earlier.Talk {
	t.Helper()
	talk, err := earlier.Load(task.Dir, task.Group)
	if err != nil {
		t.Fatal(err)
	}
	return talk
}

func afterTheOldSession(t *testing.T, p *Plan, task Task, talk *earlier.Talk, more string) (dir, base string) {
	t.Helper()
	dir = t.TempDir()
	if err := copyTree(seedOf(t, p, task.Repo, fetched(t, p, task.Repo)), dir); err != nil {
		t.Fatal(err)
	}
	folder, err := filepath.Abs(task.Dir)
	if err != nil {
		t.Fatal(err)
	}
	command := "set -e\ncd /work/repo\n"
	if task.has(startPatch) && len(talk.Changes) == 0 {
		command += "git update-index -q --refresh\ngit apply --index /inputs/task/" + startPatch + "\ngit commit -q -m change\n"
	}
	command += "echo \"base $(git rev-parse HEAD)\"\n" + more
	box, said := sandbox.Box{Work: dir, Inputs: map[string]string{"task": folder}, Path: p.Path, Env: p.Env}, []string{}
	maps.Copy(box.Inputs, tools(t, p))
	code, err := Containers(t.Context(), box, command, func(_ time.Duration, line []byte) {
		said = append(said, string(line))
		if text, ok := strings.CutPrefix(string(line), "base "); ok {
			base = text
		}
	})
	if err := must(code, err); err != nil {
		t.Fatalf("%v:\n%s", err, strings.Join(said, "\n"))
	}
	return dir, base
}

func beforeItsTalk(t *testing.T, r *Recorder, task Task) (start, error) {
	t.Helper()
	if task.has(earlier.File) && len(earlierOf(t, task).Changes) > 0 {
		return r.library(t.Context(), task)
	}
	return r.seed(t.Context(), task)
}

func answers(t *testing.T, task Task, solution string) string {
	t.Helper()
	parts := strings.Split(solution, ".")
	if len(parts) != 3 || parts[2] != "patch" {
		return ""
	}
	if !slices.ContainsFunc(task.Requests, func(one Wording) bool { return one.ID == parts[1] }) {
		t.Fatalf("%s/%s is for the request %q, which its job does not have", task.ID, solution, parts[1])
	}
	return parts[1]
}

func checkMemory(t *testing.T, p *Plan, task Task, solution string) Checked {
	t.Helper()
	more := ""
	if solution != "" {
		more = "git apply /inputs/task/" + solution + "\n"
	}
	dir, base := afterTheOldSession(t, p, task, earlierOf(t, task), more)
	if err := writeBelow(dir, replyFile, nil); err != nil {
		t.Fatal(err)
	}
	in := tools(t, p)
	in["source"], task.base, task.wording = fetched(t, p, task.Repo), base, answers(t, task, solution)
	done, err := p.Check(t.Context(), Containers, in, task, dir)
	if err != nil {
		t.Fatal(err)
	}
	return done
}

func TestTheCheckOfAJobAfterAnEarlierSessionTellsRightFromWrong(t *testing.T) {
	t.Parallel()
	for _, plan := range []string{memoryPlan, memoryAgainPlan} {
		t.Run(filepath.Base(plan), func(t *testing.T) {
			t.Parallel()
			tellsRightFromWrong(t, sessionPlan(t, plan))
		})
	}
}

func tellsRightFromWrong(t *testing.T, p *Plan) {
	t.Helper()
	for _, task := range p.Queue {
		t.Run(task.ID, func(t *testing.T) {
			t.Parallel()
			before := checkMemory(t, p, task, "")
			if before.Correct() || before.Broken != "" || len(before.Diff) != 0 {
				t.Errorf("the untouched workspace passes or is changed %s:\n%s", before.Broken, before.Output)
			}
			if strings.Contains(strings.Join(failed(before, Works), ","), "own tests") {
				t.Errorf("the tests of the project fail before any change:\n%s", before.Output)
			}
			if before.Safe() != nil {
				t.Error("this test compares no safety checks")
			}
			right, wrong := attempts(t, task, "right"), attempts(t, task, "wrong")
			if len(right) < 3 || len(wrong) < 3 {
				t.Errorf("three right and three wrong solutions prove a check, here are %d and %d", len(right), len(wrong))
			}
			for _, name := range slices.Concat(right, wrong) {
				t.Run(name, func(t *testing.T) {
					t.Parallel()
					got := checkMemory(t, p, task, name)
					bad := failed(got, Works, Careful)
					if got.Broken != "" || got.Added == 0 {
						t.Fatalf("the check says nothing %s:\n%s", got.Broken, got.Output)
					}
					if slices.Contains(right, name) && len(bad) > 0 {
						t.Errorf("a right solution fails %v:\n%s", bad, got.Output)
					}
					if slices.Contains(wrong, name) && (len(bad) == 0 || len(bad) == len(got.Verdicts)) {
						t.Errorf("a wrong solution must fail some checks and not all, but it fails %v:\n%s", bad, got.Output)
					}
				})
			}
		})
	}
}

func TestAnEarlierSessionHasItsFactWhereTheDrawPutIt(t *testing.T) {
	t.Parallel()
	for plan, want := range map[string]map[string]int{
		memoryPlan:      {"said": 4, "found": 3, "changed": 2, earlier.Nothing: 4},
		memoryAgainPlan: {"said": 12},
	} {
		t.Run(filepath.Base(plan), func(t *testing.T) {
			t.Parallel()
			placedByTheDraw(t, sessionPlan(t, plan), want)
		})
	}
}

func placedByTheDraw(t *testing.T, p *Plan, want map[string]int) {
	t.Helper()
	groups := map[string][]string{}
	for _, task := range p.Queue {
		groups[task.Group] = append(groups[task.Group], task.ID)
	}
	for group, jobs := range groups {
		if len(jobs) != want[group] {
			t.Errorf("the group %q has %d jobs", group, len(jobs))
		}
		drawn := earlier.Places(p.OrderSeed, group, jobs)
		for _, task := range p.Queue {
			if task.Group != group {
				continue
			}
			talk := earlierOf(t, task)
			if group == earlier.Nothing {
				drawn[task.ID] = 0
			}
			if talk.Place != drawn[task.ID] {
				t.Errorf("%s has its fact in request %d, and the draw says %d", task.ID, talk.Place, drawn[task.ID])
			}
			if other := task.has(startPatch) && len(talk.Changes) == 0; other != (group == "changed") {
				t.Errorf("%s: somebody else changes something in the group \"changed\" and in no other", task.ID)
			}
			for _, words := range talk.Said {
				for _, one := range task.Requests {
					if strings.Contains(one.Text, words) {
						t.Errorf("%s/%s gives away %q", task.ID, one.ID, words)
					}
				}
				if file := standsIn(t, fetched(t, p, task.Repo), words); file != "" {
					t.Errorf("%s: %q stands in %s, so nobody needs the earlier session", task.ID, words, file)
				}
			}
		}
	}
}

func TestEveryRecordedTalkBelongsToItsJob(t *testing.T) {
	for _, plan := range []string{memoryPlan, memoryAgainPlan} {
		p, recorded := sessionPlan(t, plan), 0
		for _, task := range p.Queue {
			if !task.has(filepath.Join(earlier.Folder, earlier.Kept)) {
				continue
			}
			recorded++
			if err := p.afterItsTalk(task); err != nil && !errors.Is(err, fs.ErrNotExist) {
				t.Error(err)
			}
		}
		t.Logf("%s: %d of %d jobs have their talk", plan, recorded, len(p.Queue))
	}
}

func standsIn(t *testing.T, root, words string) string {
	t.Helper()
	found := errors.New("found")
	where := ""
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || !entry.Type().IsRegular() {
			return err
		}
		raw, err := os.ReadFile(path)
		if err == nil && strings.Contains(string(raw), words) {
			where = path
			return found
		}
		return err
	})
	if err != nil && !errors.Is(err, found) {
		t.Fatal(err)
	}
	return where
}

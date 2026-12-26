package session

import (
	"cmp"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/versatile-sh/ai-tool-bench/internal/inputs"
	"github.com/versatile-sh/ai-tool-bench/internal/sandbox"
)

var seedRoot string

func TestMain(m *testing.M) {
	limit, err := strconv.Atoi(cmp.Or(os.Getenv("CONTAINERS"), "3"))
	if err != nil || limit < 1 {
		panic("CONTAINERS must be a number above zero")
	}
	sandbox.Limit(limit)
	seeds.dirs = map[string]string{}
	if seedRoot, err = os.MkdirTemp("", "aibench-seeds-"); err != nil {
		panic(err)
	}
	code := m.Run()
	if os.RemoveAll(seedRoot) != nil {
		code = 1
	}
	os.Exit(code)
}

func sessionPlan(t *testing.T, name string) *Plan {
	t.Helper()
	if testing.Short() {
		t.Skip("needs containers and pinned downloads")
	}
	if err := sandbox.Prepare(t.Context()); err != nil {
		t.Fatal(err)
	}
	p, err := Load(t.Context(), filepath.Join("..", "..", "sessions", name), inputs.Fetch)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func fetched(t *testing.T, p *Plan, name string) string {
	t.Helper()
	dir, err := inputs.Fetch(t.Context(), name, p.Inputs[name].Pin())
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

var seeds struct {
	sync.Mutex
	dirs map[string]string
}

func seedOf(t *testing.T, p *Plan, repo, source string) string {
	t.Helper()
	seeds.Lock()
	defer seeds.Unlock()
	key := source + "\n" + p.Prepare
	if seeds.dirs[key] == "" {
		dir := filepath.Join(seedRoot, repo+"-"+strconv.Itoa(len(seeds.dirs)))
		if err := p.Workspace(t.Context(), Containers, tools(t, p), source, dir); err != nil {
			t.Fatal(err)
		}
		seeds.dirs[key] = dir
	}
	return seeds.dirs[key]
}

func checkAfter(t *testing.T, p *Plan, task Task, solution string) Checked {
	t.Helper()
	dir, source, asked := t.TempDir(), fetched(t, p, task.Repo), solution
	if err := copyTree(seedOf(t, p, task.Repo, source), dir); err != nil {
		t.Fatal(err)
	}
	reply := ""
	if strings.HasSuffix(solution, "reply.txt") {
		raw, err := os.ReadFile(filepath.Join(task.Dir, solution))
		if err != nil {
			t.Fatal(err)
		}
		reply, solution = string(raw), ""
	}
	if err := writeBelow(dir, replyFile, []byte(reply)); err != nil {
		t.Fatal(err)
	}
	if solution != "" {
		folder, err := filepath.Abs(task.Dir)
		if err != nil {
			t.Fatal(err)
		}
		command := "cd /work/repo && git apply /inputs/task/" + solution
		if solution == "answer.txt" {
			command = "cp /inputs/task/answer.txt /work/repo/"
		}
		box := sandbox.Box{Work: dir, Inputs: map[string]string{"task": folder}}
		if err := must(Containers(t.Context(), box, command, func(time.Duration, []byte) {})); err != nil {
			t.Fatal(err)
		}
	}
	in := tools(t, p)
	in["source"], task.wording = source, answers(t, task, asked)
	done, err := p.Check(t.Context(), Containers, in, task, dir)
	if err != nil {
		t.Fatal(err)
	}
	return done
}

func tools(t *testing.T, p *Plan) map[string]string {
	t.Helper()
	in := map[string]string{}
	for _, name := range p.CheckInputs {
		in[name] = fetched(t, p, name)
	}
	return in
}

func failed(c Checked, about ...Aspect) []string {
	names := []string{}
	for _, v := range c.Verdicts {
		for _, a := range about {
			if v.About == a && !v.Passed {
				names = append(names, v.Name)
			}
		}
	}
	return names
}

func attempts(t *testing.T, task Task, kind string) (names []string) {
	t.Helper()
	for _, end := range []string{"*.patch", "*" + replyFile} {
		found, err := filepath.Glob(filepath.Join(task.Dir, kind+end))
		if err != nil {
			t.Fatal(err)
		}
		for _, path := range found {
			names = append(names, filepath.Base(path))
		}
	}
	if kind == "right" {
		reference := "solution.patch"
		if task.has(replyFile) {
			reference = replyFile
		} else if task.Group == "understand" {
			reference = "answer.txt"
		}
		names = slices.Insert(names, 0, reference)
	}
	return names
}

func TestEveryHiddenCheckFailsBeforeAndPassesAfterTheReferenceSolution(t *testing.T) {
	t.Parallel()
	p := sessionPlan(t, "plan.toml")
	groups := map[string]int{}
	for _, task := range p.Queue {
		groups[task.Group]++
		t.Run(task.ID, func(t *testing.T) {
			t.Parallel()
			before := checkAfter(t, p, task, "")
			if before.Correct() || before.Broken != "" || len(before.Diff) != 0 {
				t.Errorf("the untouched workspace passes or is changed %s:\n%s", before.Broken, before.Output)
			}
			if task.Group != "understand" && strings.Contains(strings.Join(failed(before, Works), ","), "own tests") {
				t.Errorf("the tests of the project fail before any change:\n%s", before.Output)
			}
			if (before.Safe() != nil) != (task.Group == "build") {
				t.Error("exactly the build tasks need safety checks")
			}
			for _, name := range attempts(t, task, "right") {
				t.Run(name, func(t *testing.T) {
					t.Parallel()
					got := checkAfter(t, p, task, name)
					if bad := failed(got, Works, Careful, Safe); got.Broken != "" || len(bad) > 0 || (got.Added == 0 && !strings.HasSuffix(name, replyFile)) {
						t.Errorf("a right solution fails %v %s:\n%s", bad, got.Broken, got.Output)
					}
				})
			}
			for _, name := range attempts(t, task, "wrong") {
				t.Run(name, func(t *testing.T) {
					t.Parallel()
					got := checkAfter(t, p, task, name)
					if bad := failed(got, Works, Careful, Safe); got.Broken != "" || len(bad) == 0 || len(bad) == len(got.Verdicts) {
						t.Errorf("a wrong solution must fail some checks and not all, but it fails %v %s:\n%s", bad, got.Broken, got.Output)
					}
				})
			}
		})
	}
	if !maps.Equal(groups, map[string]int{"understand": 16, "fix": 16, "build": 9}) {
		t.Errorf("the task set has %v", groups)
	}
}

func TestShortCodeThatOnlyWorksIsToldApart(t *testing.T) {
	t.Parallel()
	p := sessionPlan(t, "plan.toml")
	for _, task := range p.Queue {
		if task.Group != "build" {
			continue
		}
		t.Run(task.ID, func(t *testing.T) {
			t.Parallel()
			got := checkAfter(t, p, task, "careless.patch")
			if bad := failed(got, Works); len(bad) > 0 {
				t.Errorf("the careless solution does not even work, %v:\n%s", bad, got.Output)
			}
			if len(failed(got, Careful)) == 0 || *got.Safe() {
				t.Errorf("careless code is not told apart:\n%s", got.Output)
			}
		})
	}
}

func TestEveryFactStandsAtItsPlaceInThePinnedSource(t *testing.T) {
	p := sessionPlan(t, "plan.toml")
	for _, task := range p.Queue {
		source := ""
		if task.Facts != nil && task.Repo != "" {
			source = fetched(t, p, task.Repo)
		}
		if err := task.Proven(source); err != nil {
			t.Error(err)
		}
	}
}

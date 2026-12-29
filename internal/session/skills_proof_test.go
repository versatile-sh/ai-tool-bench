package session

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/BurntSushi/toml"

	"github.com/versatile-sh/ai-tool-bench/internal/inputs"
	"github.com/versatile-sh/ai-tool-bench/internal/judge"
	"github.com/versatile-sh/ai-tool-bench/internal/sandbox"
)

const (
	ownTests   = "check/own-tests.sh"
	hiddenOnes = "mkdir -p /work/out && sh /inputs/lib/check.sh"
)

type trial struct{ name, give, run string }

func everySkill(t *testing.T) map[string]*Plan {
	t.Helper()
	paths, err := filepath.Glob("../../sessions/skills/*/plan.toml")
	if err != nil || len(paths) == 0 {
		t.Fatalf("no test of a skill was found: %v", err)
	}
	plans := map[string]*Plan{}
	for _, path := range paths {
		name := filepath.Base(filepath.Dir(path))
		plans[name] = sessionPlan(t, filepath.Join("skills", name, "plan.toml"))
	}
	return plans
}

func trials(t *testing.T, p *Plan, task Task, faults bool) []trial {
	t.Helper()
	out := []trial{}
	if task.has(ownTests) {
		out = append(out, trial{"own tests", "", "sh /inputs/check/own-tests.sh && echo PASS own tests"})
	}
	if faults {
		out = append(out, trial{"start", "", hiddenOnes}, trial{"solution", "git apply /inputs/task/solution.patch", hiddenOnes})
	}
	check := fmt.Sprintf("%stimeout -k 2 %d %s", keepChanges, cmp.Or(p.CheckSeconds, checkSeconds), p.CheckCommand)
	out = append(out, trial{"empty", "", check})
	answers, err := os.ReadDir(filepath.Join(task.Dir, "answers"))
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range answers {
		give := "cp -r /inputs/task/answers/" + a.Name() + "/. ."
		if strings.HasSuffix(a.Name(), ".patch") {
			give = "git apply /inputs/task/answers/" + a.Name()
		}
		out = append(out, trial{strings.TrimSuffix(a.Name(), ".patch"), give, check})
	}
	return out
}

func try(t *testing.T, r *Recorder, task Task, all []trial) map[string][]byte {
	t.Helper()
	seed, err := r.seed(t.Context(), task)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := copyTree(seed.dir, dir); err != nil {
		t.Fatal(err)
	}
	in, err := r.mounts(t.Context(), r.Plan.CheckInputs)
	if err != nil {
		t.Fatal(err)
	}
	for name, folder := range map[string]string{"lib": r.Plan.lib(), "task": task.Dir, "check": filepath.Join(task.Dir, checkFolder)} {
		if in[name], err = filepath.Abs(folder); err != nil {
			t.Fatal(err)
		}
	}
	if in["judge"], err = r.Plan.compiled(t.Context()); err != nil {
		t.Fatal(err)
	}
	env := maps.Clone(r.Plan.Env)
	if env == nil {
		env = map[string]string{}
	}
	env["TASK"], env["PART"], env["BASE"], env["REPLY"] = task.ID, "0", seed.base, "/work/"+replyFile
	command := "mkdir /work/said && mv /work/repo /work/start || exit 1\n"
	for i, one := range all {
		command += fmt.Sprintf("cp -a /work/start /work/repo && cd /work/repo && { %s\n} >/work/said/%d 2>&1 || { cat /work/said/%[2]d; exit 1; }\n(%[3]s\n) >/work/said/%[2]d 2>&1\ncd /work && mv repo left-%[2]d || exit 1\n", cmp.Or(one.give, ":"), i, one.run)
	}
	said := []string{}
	box := sandbox.Box{Work: dir, Inputs: in, Path: r.Plan.Path, Env: env, Timeout: 40 * time.Minute}
	if err := must(Containers(t.Context(), box, command, func(_ time.Duration, line []byte) { said = append(said, string(line)) })); err != nil {
		t.Fatalf("%v:\n%s", err, strings.Join(said, "\n"))
	}
	out := map[string][]byte{}
	for i, one := range all {
		if out[one.name], err = readBelow(dir, fmt.Sprintf("said/%d", i)); err != nil {
			t.Fatal(err)
		}
	}
	return out
}

func unproven(facts judge.Facts, start, solution map[string]bool) []string {
	out := []string{}
	for _, f := range facts.Faults {
		if passed, ran := start[f.Name]; passed || !ran {
			out = append(out, "no hidden test of the fault "+f.Name+" fails at the start")
		}
		if !solution[f.Name] {
			out = append(out, "the solution does not repair "+f.Name)
		}
	}
	for _, f := range facts.Traps {
		if !start[f.Name] {
			out = append(out, "the trap "+f.Name+" has no hidden test that passes at the start")
		}
	}
	for name, passed := range solution {
		if !passed {
			out = append(out, "the solution fails "+name)
		}
	}
	return out
}

func unseen(t *testing.T, task Task, said map[string][]byte) (out []string) {
	t.Helper()
	var facts struct {
		Faults []struct {
			Name string
			New  bool
		}
	}
	if _, err := toml.DecodeFile(filepath.Join(task.Dir, checkFolder, factsFile), &facts); err != nil && !errors.Is(err, fs.ErrNotExist) {
		t.Fatal(err)
	}
	shown := map[string]bool{}
	for name, raw := range said {
		verdicts := judge.Verdicts(raw)
		faults := []string{}
		for _, f := range facts.Faults {
			if passed, ran := verdicts[f.Name]; ran && !passed {
				faults = append(faults, f.Name)
			}
			delete(verdicts, f.Name)
		}
		if strings.HasPrefix(name, "wrong") && len(verdicts) > 0 && !slices.Contains(slices.Collect(maps.Values(verdicts)), false) {
			for _, fault := range faults {
				shown[fault] = true
			}
		}
	}
	for _, f := range facts.Faults {
		if f.New && !shown[f.Name] {
			out = append(out, "no wrong answer in which everything else works shows "+f.Name)
		}
	}
	return out
}

func doubts(kind string, task Task, raw []byte) (problems []string, counts []Count) {
	done := Checked{}
	verdicts := judge.Verdicts(raw)
	for line := range strings.Lines(string(raw)) {
		var c Count
		if n, err := fmt.Sscanf(line, "COUNT %s %d %d", &c.Name, &c.Right, &c.Of); err == nil && n == 3 {
			counts = append(counts, c)
		}
	}
	for _, name := range slices.Concat(task.Checks.Works, task.Checks.Careful, task.Checks.Safe) {
		passed, said := verdicts[name]
		if !said {
			problems = append(problems, "the judge says nothing about "+name)
		}
		done.Verdicts = append(done.Verdicts, Verdict{Name: name, Passed: passed})
	}
	if len(counts) < 2 {
		return append(problems, "the judge must print two counts, first the one that decides"), counts
	}
	first, second := counts[0], counts[1]
	switch {
	case first.Of == 0:
		problems = append(problems, "the number that decides counts nothing")
	case kind == "empty" && first.Right != 0:
		problems = append(problems, "an empty answer gets points")
	case kind == "right" && (first.Right != first.Of || second.Right != second.Of || second.Of == 0):
		problems = append(problems, "a right answer does not get everything")
	case kind == "wrong" && 2*first.Right >= first.Of && 2*second.Right >= second.Of:
		problems = append(problems, "a wrong answer gets half or more in both numbers")
	case !slices.Contains([]string{"empty", "right", "wrong"}, kind):
		problems = append(problems, "an answer is right or wrong, and its name says so")
	}
	if done.Correct() != (kind == "right") {
		problems = append(problems, fmt.Sprintf("the job counts as done: %t", done.Correct()))
	}
	return problems, counts
}

func TestTheJudgeOfASkillTellsRightFromWrong(t *testing.T) {
	for name, p := range everySkill(t) {
		t.Run(name, func(t *testing.T) { proveJudge(t, p, "plan.toml") })
	}
}

func proveJudge(t *testing.T, p *Plan, plan string) {
	t.Helper()
	r := &Recorder{Plan: p, Engine: Containers, Fetch: inputs.Fetch, temp: t.TempDir(), inputs: map[string]string{}, seeds: map[string]start{}}
	fields := counted(t, p, plan)
	t.Run("tasks", func(t *testing.T) {
		for _, task := range p.Queue {
			t.Run(task.ID, func(t *testing.T) {
				t.Parallel()
				facts, err := judge.Place{Check: filepath.Join(task.Dir, checkFolder)}.Facts()
				if err != nil && !errors.Is(err, fs.ErrNotExist) {
					t.Fatal(err)
				}
				said := try(t, r, task, trials(t, p, task, len(facts.Faults) > 0))
				if own, asked := said["own tests"]; asked && !judge.Verdicts(own)["own tests"] {
					t.Errorf("the project's own tests fail before the agent starts:\n%s", own)
				}
				if len(facts.Faults) > 0 {
					for _, problem := range unproven(facts, judge.Verdicts(said["start"]), judge.Verdicts(said["solution"])) {
						t.Errorf("%s\nstart:\n%s\nsolution:\n%s", problem, said["start"], said["solution"])
					}
				}
				for _, problem := range unseen(t, task, said) {
					t.Error(problem)
				}
				tried := map[string]int{}
				for _, name := range slices.Sorted(maps.Keys(said)) {
					if slices.Contains([]string{"own tests", "start", "solution"}, name) {
						continue
					}
					kind, _, _ := strings.Cut(name, "-")
					tried[kind]++
					problems, counts := doubts(kind, task, said[name])
					row := Measures{}
					row.count(counts)
					for _, field := range fields {
						if _, there := row.Counts[field]; !there {
							problems = append(problems, fmt.Sprintf("the case compares %q, and no row would have it", field))
						}
					}
					if len(problems) > 0 {
						t.Errorf("%s: %s\n%s", name, strings.Join(problems, "; "), said[name])
					}
				}
				if tried["right"] < 2 || tried["wrong"] < 2 {
					t.Errorf("two right and two wrong answers prove a judge, here are %v", tried)
				}
			})
		}
	})
}

func counted(t *testing.T, p *Plan, plan string) []string {
	t.Helper()
	parts, row, fields := p.Parts, asJSON(t, Measures{}), []string{}
	if len(parts) == 0 {
		parts = []Part{{}}
	}
	for _, part := range parts {
		var c struct{ Metrics []struct{ Field string } }
		if _, err := toml.DecodeFile(Declared(filepath.Join(p.Dir, plan), part.Name), &c); err != nil {
			t.Fatal(err)
		}
		for _, metric := range c.Metrics {
			if !strings.Contains(row, `"`+metric.Field+`":`) {
				fields = append(fields, metric.Field)
			}
		}
	}
	if len(fields) == 0 {
		t.Error("the case compares nothing that the judge counts")
	}
	return fields
}

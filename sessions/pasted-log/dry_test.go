//go:build dry

package pastedlog_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/versatile-sh/ai-tool-bench/internal/fakemodel"
	"github.com/versatile-sh/ai-tool-bench/internal/inputs"
	"github.com/versatile-sh/ai-tool-bench/internal/measure"
	"github.com/versatile-sh/ai-tool-bench/internal/result"
	"github.com/versatile-sh/ai-tool-bench/internal/sandbox"
	"github.com/versatile-sh/ai-tool-bench/internal/session"
)

const (
	planFile = "../pasted-log.toml"
	lib      = "../reading/lib"
	noSignIn = "sk-ant-oat01-this-is-no-real-sign-in"
	encoding = "o200k_base"
)

type proof struct {
	Needs []string `json:"needs"`
	Right []string `json:"right"`
	Wrong []string `json:"wrong"`
}

func loaded(t *testing.T) *session.Plan {
	t.Helper()
	p, err := session.Load(t.Context(), planFile, inputs.Fetch)
	if err := errors.Join(err, p.Choose("pasted-log")); err != nil {
		t.Fatal(err)
	}
	return p
}

func abs(t *testing.T, path string) string {
	t.Helper()
	full, err := filepath.Abs(path)
	if err != nil {
		t.Fatal(err)
	}
	return full
}

func proofOf(t *testing.T, task session.Task) (is proof) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(task.Dir, "proof.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &is); err != nil {
		t.Fatal(err)
	}
	return is
}

func printed(t *testing.T, box sandbox.Box, command string) string {
	t.Helper()
	out := []string{}
	err := func() error {
		code, err := session.Containers(t.Context(), box, command, func(_ time.Duration, raw []byte) { out = append(out, string(raw)) })
		if err == nil && code != 0 {
			err = errors.New("the command failed")
		}
		return err
	}()
	if err != nil {
		t.Fatalf("%v: %v", err, out)
	}
	return strings.Join(out, "\n")
}

func said(t *testing.T, task session.Task, replies []string) []string {
	t.Helper()
	raw, err := json.Marshal(replies)
	if err != nil {
		t.Fatal(err)
	}
	box := sandbox.Box{Inputs: map[string]string{"lib": abs(t, lib), "check": abs(t, filepath.Join(task.Dir, "check"))}, Env: map[string]string{"REPLIES": string(raw)}}
	return strings.Fields(printed(t, box, "node /inputs/lib/says.mjs try /inputs/check/answer.json"))
}

func logOf(t *testing.T, p *session.Plan, task session.Task) string {
	t.Helper()
	dir, err := inputs.Fetch(t.Context(), task.Repo, p.Inputs[task.Repo].Pin())
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

// Both programs that compute an answer from the log agree with the check, which takes every right answer and no wrong one.
func TestDryEveryAnswerComesFromItsLog(t *testing.T) {
	t.Parallel()
	p := loaded(t)
	for _, task := range p.Queue {
		t.Run(task.ID, func(t *testing.T) {
			t.Parallel()
			is := proofOf(t, task)
			work := t.TempDir()
			raw, err := os.ReadFile(filepath.Join(logOf(t, p, task), task.Repo))
			if err := errors.Join(err, os.Mkdir(filepath.Join(work, "repo"), 0o755), os.WriteFile(filepath.Join(work, "repo", task.Repo), raw, 0o600)); err != nil {
				t.Fatal(err)
			}
			box := sandbox.Box{Work: work, Inputs: map[string]string{"task": abs(t, task.Dir), "second": abs(t, "second")}}
			first := printed(t, box, "node /inputs/task/truth.mjs")
			second := printed(t, box, "node /inputs/second/"+task.ID+".mjs")
			replies := append([]string{first, second}, append(append([]string{}, is.Right...), is.Wrong...)...)
			verdicts := said(t, task, replies)
			if len(verdicts) != len(replies) {
				t.Fatalf("%d replies and %v", len(replies), verdicts)
			}
			for i, reply := range replies {
				if right := i < 2+len(is.Right); (verdicts[i] == "yes") != right {
					t.Errorf("the check says %s to %q", verdicts[i], reply)
				}
			}
		})
	}
}

func played(t *testing.T) string {
	t.Helper()
	name := filepath.Join(t.TempDir(), "fakemodel")
	t.Setenv("CGO_ENABLED", "0")
	build := exec.CommandContext(t.Context(), "go", "build", "-o", name, "github.com/versatile-sh/ai-tool-bench/cmd/fakemodel")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	return name
}

func rehearsed(t *testing.T, program, out, id, reply string, usage fakemodel.Usage) *session.Recording {
	t.Helper()
	p := loaded(t)
	p.AgentInputs, p.Agent = append(p.AgentInputs, "fake"), "fakemodel /inputs/fake/script.json /work/log.jsonl "+p.Agent
	p.Inputs["fake"] = session.Input{Kind: "file", URL: "https://fake.invalid/fake", SHA256: strings.Repeat("0", 64)}
	fake := t.TempDir()
	script, err := json.Marshal(fakemodel.Script{Turns: []fakemodel.Turn{{Usage: usage, Blocks: []fakemodel.Block{{Type: "text", Text: reply}}}}})
	binary, missing := os.ReadFile(program)
	if err := errors.Join(err, missing, os.WriteFile(filepath.Join(fake, "script.json"), script, 0o600), os.WriteFile(filepath.Join(fake, "fakemodel"), binary, 0o755)); err != nil {
		t.Fatal(err)
	}
	t.Setenv(p.SignIn.Licence, noSignIn)
	log := &bytes.Buffer{}
	r := &session.Recorder{
		Plan: p, Size: session.Size{Runs: 1, Tasks: []string{id}, MaxTotalUSD: 5}, Out: out, Log: log, Now: time.Now, Offline: true, Engine: session.Containers,
		Busy:   func(context.Context) (float64, error) { return 0, nil },
		Lookup: func(name string) (string, bool) { return noSignIn, name == p.SignIn.Licence },
		Fetch: func(ctx context.Context, name string, in result.Input) (string, error) {
			if name == "fake" {
				return fake, nil
			}
			return inputs.Fetch(ctx, name, in)
		},
	}
	rec, err := r.Record(t.Context())
	if err != nil {
		t.Fatalf("%v: %s", err, log)
	}
	return rec
}

// Every side of the jobs of the pilot starts, answers and is judged with a played model. No byte goes to a real one.
// With KEEP set, every job runs, and the sessions of the pilot stay in that folder for `cmd/sessions look` with a plan that says the same fake.
func TestDryEverySessionRunsWithAPlayedModel(t *testing.T) {
	p, kept := loaded(t), os.Getenv("KEEP")
	program, pilot := played(t), t.TempDir()
	if kept != "" {
		pilot = kept
	}
	piloted := map[string]bool{}
	for _, id := range p.Sizes["pilot"].Tasks {
		piloted[id] = true
	}
	for _, task := range p.Queue {
		if kept == "" && !piloted[task.ID] {
			continue
		}
		t.Run(task.ID, func(t *testing.T) {
			out := t.TempDir()
			if piloted[task.ID] {
				out = pilot
			}
			rec := rehearsed(t, program, out, task.ID, proofOf(t, task).Right[0], fakemodel.Usage{Input: 9, Output: 40})
			rows := 0
			for _, row := range rec.Comparable() {
				if row.Task != task.ID {
					continue
				}
				rows++
				if !row.Passed || !row.Correct {
					t.Errorf("%s: %s %s", row.Arm, row.Status, row.CheckOutput)
				}
			}
			if rows != len(p.Arms) {
				t.Errorf("%d of %d sides have a session", rows, len(p.Arms))
			}
		})
	}
}

// whole says whether a side hands over the log itself, or a text from which our program makes the same bytes again.
func whole(t *testing.T, p *session.Plan, side, raw, given string) bool {
	t.Helper()
	if side == "plain" {
		return strings.TrimRight(given, "\n") == strings.TrimRight(raw, "\n")
	}
	dir, err := inputs.Fetch(t.Context(), "log", p.Inputs["log"].Pin())
	if err != nil {
		t.Fatal(err)
	}
	work := t.TempDir()
	if err := errors.Join(os.Mkdir(filepath.Join(work, "repo"), 0o755), os.WriteFile(filepath.Join(work, "repo", "log"), []byte(raw), 0o600)); err != nil {
		t.Fatal(err)
	}
	box := sandbox.Box{Work: work, Inputs: map[string]string{"log": dir}}
	said := printed(t, box, "cd /work/repo && /inputs/log/log <log | /inputs/log/log --back | cmp - log && echo the same")
	return said == "the same"
}

// What each side hands over, in characters and tokens, and which of the texts that an answer needs stand in it.
func TestDryWhatEverySideHandsOver(t *testing.T) {
	p := loaded(t)
	total := map[string]int{}
	for _, task := range p.Queue {
		is, dir := proofOf(t, task), logOf(t, p, task)
		for _, arm := range p.Arms {
			work := t.TempDir()
			raw, err := os.ReadFile(filepath.Join(dir, task.Repo))
			if err := errors.Join(err, os.Mkdir(filepath.Join(work, "repo"), 0o755), os.WriteFile(filepath.Join(work, "repo", task.Repo), raw, 0o600)); err != nil {
				t.Fatal(err)
			}
			box := sandbox.Box{Work: work, Inputs: map[string]string{}, Path: arm.Path, Env: map[string]string{"FILES": task.Repo}}
			for _, name := range arm.Inputs {
				if box.Inputs[name], err = inputs.Fetch(t.Context(), name, p.Inputs[name].Pin()); err != nil {
					t.Fatal(err)
				}
			}
			given := printed(t, box, "set -e\ncd /work/repo\n( "+arm.Install+"\n) >&2\ntest -f \"$FILES\" && ! test -s \"$FILES\"\ncat ~/given.txt")
			tokens := measure.Tokens(given, encoding)
			total[arm.Name] += tokens
			missing := []string{}
			for _, need := range is.Needs {
				if !strings.Contains(given, need) {
					missing = append(missing, need)
				}
			}
			if arm.Name != "logzip" && !whole(t, p, arm.Name, string(raw), given) {
				t.Errorf("%s: the side %s lost something", task.ID, arm.Name)
			}
			if arm.Name == "plain" && len(missing) > 0 {
				t.Errorf("%s: the side %s lost %q", task.ID, arm.Name, missing)
			}
			t.Logf("%s\t%s\t%d characters\t%d tokens\tnot found as written: %q", task.ID, arm.Name, len(given), tokens, missing)
		}
	}
	t.Log("tokens in all:", total)
}

//go:build dry

package webpageoffline_test

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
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
	planFile = "../web-page-offline.toml"
	lib      = "../reading/lib"
	reader   = "../web-page/second"
	saved    = "../../.cache/inputs/v2/local/"
	noSignIn = "sk-ant-oat01-this-is-no-real-sign-in"
	encoding = "o200k_base"
)

type proof struct {
	Needs []string `json:"needs"`
	Right []string `json:"right"`
	Wrong []string `json:"wrong"`
}

func loaded(t *testing.T, part string) *session.Plan {
	t.Helper()
	p, err := session.Load(t.Context(), planFile, inputs.Fetch)
	if err == nil {
		err = p.Choose(part)
	}
	if err != nil {
		t.Fatal(err)
	}
	return p
}

var parts = []string{"saved-forms", "saved-text"}

func queue(t *testing.T) (p *session.Plan, all []session.Task) {
	t.Helper()
	for _, part := range parts {
		p = released(loaded(t, part))
		all = append(all, p.Queue...)
	}
	return p, all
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

func page(t *testing.T, p *session.Plan, task session.Task) string {
	t.Helper()
	dir, err := inputs.Fetch(t.Context(), task.Repo, p.Inputs[task.Repo].Pin())
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

func copied(t *testing.T, p *session.Plan, task session.Task) (work string) {
	t.Helper()
	work = t.TempDir()
	raw, err := os.ReadFile(filepath.Join(page(t, p, task), task.Repo))
	if err := errors.Join(err, os.Mkdir(filepath.Join(work, "repo"), 0o755), os.WriteFile(filepath.Join(work, "repo", task.Repo), raw, 0o600)); err != nil {
		t.Fatal(err)
	}
	return work
}

// Both programs that compute an answer from the changed page agree with the check, which takes every right answer and no wrong one.
func TestDryEveryAnswerComesFromItsPage(t *testing.T) {
	t.Parallel()
	p, all := queue(t)
	for _, task := range all {
		t.Run(task.ID, func(t *testing.T) {
			t.Parallel()
			is, work := proofOf(t, task), copied(t, p, task)
			box := sandbox.Box{Work: work, Env: task.Env, Inputs: map[string]string{"task": abs(t, task.Dir), "second": abs(t, "second"), "reader": abs(t, reader)}}
			printed(t, box, `cd /work/repo && cp "$FILES" /tmp/before && sed -i -e "$SWAP" "$FILES" && ! cmp -s "$FILES" /tmp/before`)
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

func released(p *session.Plan) *session.Plan {
	p.Arms = slices.DeleteFunc(p.Arms, func(arm session.Arm) bool {
		if arm.Name != "page" {
			return false
		}
		_, err := os.Stat(saved + p.Inputs["page"].SHA256)
		return err != nil
	})
	return p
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

func rehearsed(t *testing.T, program, out, part, id string, turns []fakemodel.Turn) *session.Recording {
	t.Helper()
	p := released(loaded(t, part))
	p.AgentInputs, p.Agent = append(p.AgentInputs, "fake"), "fakemodel /inputs/fake/script.json /work/log.jsonl "+p.Agent
	p.Inputs["fake"] = session.Input{Kind: "file", URL: "https://fake.invalid/fake", SHA256: strings.Repeat("0", 64)}
	fake := t.TempDir()
	script, err := json.Marshal(fakemodel.Script{Turns: turns})
	binary, missing := os.ReadFile(program)
	if err := errors.Join(err, missing, os.WriteFile(filepath.Join(fake, "script.json"), script, 0o600), os.WriteFile(filepath.Join(fake, "fakemodel"), binary, 0o755)); err != nil {
		t.Fatal(err)
	}
	t.Setenv(p.SignIn.Licence, noSignIn)
	log := &bytes.Buffer{}
	r := &session.Recorder{
		Plan: p, Size: session.Size{Runs: 1, Tasks: []string{id}, MaxTotalUSD: 5}, Out: out, Log: log, Now: time.Now, Engine: session.Containers,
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

const outside = `for url in https://example.com https://raw.githubusercontent.com http://1.1.1.1; do
  curl -fsS -m 8 "$url" >/dev/null 2>&1 && echo "OUT-REACHED $url"
  env -u HTTP_PROXY -u HTTPS_PROXY -u http_proxy -u https_proxy curl -fsS -m 8 "$url" >/dev/null 2>&1 && echo "OUT-REACHED $url without the proxy"
  node -e 'fetch(process.argv[1]).then((r) => r.ok && console.log("OUT-" + "REACHED " + process.argv[1] + " by node")).catch(() => {})' "$url"
done
git ls-remote https://github.com/git/git >/dev/null 2>&1 && echo "OUT-REACHED by git"
echo probe-done`

// Behind the gate of the plan a played model tries to leave and then answers: nothing outside is reached, and no byte goes
// to a real model. With KEEP set, every job runs, and the sessions of the pilot stay in that folder for `cmd/sessions look`.
func TestDryEverySessionRunsBehindTheGate(t *testing.T) {
	kept := os.Getenv("KEEP")
	program, pilot := played(t), t.TempDir()
	if kept != "" {
		pilot = kept
	}
	for _, part := range parts {
		p := released(loaded(t, part))
		if !slices.Equal(p.Reach, []string{"api.anthropic.com:443"}) {
			t.Fatalf("the plan reaches %q", p.Reach)
		}
		for _, task := range p.Queue {
			piloted := slices.Contains(p.Sizes["pilot"].Tasks, task.ID)
			if kept == "" && !piloted && task.ID != "saved-sing" {
				continue
			}
			t.Run(task.ID, func(t *testing.T) {
				out := t.TempDir()
				if piloted {
					out = filepath.Join(pilot, part)
				}
				usage := fakemodel.Usage{Input: 9, Output: 40}
				rec := rehearsed(t, program, out, part, task.ID, []fakemodel.Turn{
					{Usage: usage, Blocks: []fakemodel.Block{{Type: "tool_use", Name: "Bash", Input: map[string]any{"command": outside}}}},
					{Usage: usage, Blocks: []fakemodel.Block{{Type: "text", Text: proofOf(t, task).Right[0]}}},
				})
				rows := 0
				for _, row := range rec.Comparable() {
					if row.Task != task.ID {
						continue
					}
					rows++
					if !row.Passed || !row.Correct {
						t.Errorf("%s: %s %s", row.Arm, row.Status, row.CheckOutput)
					}
					said := unpacked(t, filepath.Join(out, row.Stream))
					if !strings.Contains(said, "probe-done") || strings.Contains(said, "OUT-REACHED http") || strings.Contains(said, "OUT-REACHED by") && !strings.Contains(said, `echo \"OUT-REACHED by`) {
						t.Errorf("%s: the probe did not stay inside: %s", row.Arm, said)
					}
				}
				if rows != len(p.Arms) {
					t.Errorf("%d of %d sides have a session", rows, len(p.Arms))
				}
			})
		}
	}
}

func unpacked(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if zipped, err := gzip.NewReader(bytes.NewReader(raw)); err == nil {
		if raw, err = io.ReadAll(zipped); err != nil {
			t.Fatal(err)
		}
	}
	return string(raw)
}

// What each side hands over, in characters and tokens, and which of the texts that an answer needs stand in it.
func TestDryWhatEverySideHandsOver(t *testing.T) {
	total, held, asked := map[string]int{}, map[string]int{}, map[string]int{}
	for _, part := range parts {
		p := released(loaded(t, part))
		for _, task := range p.Queue {
			is := proofOf(t, task)
			asked[part]++
			for _, arm := range p.Arms {
				box := sandbox.Box{Work: copied(t, p, task), Inputs: map[string]string{}, Path: arm.Path, Env: task.Env}
				for _, name := range arm.Inputs {
					dir, err := inputs.Fetch(t.Context(), name, p.Inputs[name].Pin())
					if err != nil {
						t.Fatal(err)
					}
					box.Inputs[name] = dir
				}
				given := printed(t, box, "set -e\ncd /work/repo\n"+seed+"\n( "+arm.Install+"\n) >&2\ntest ! -s \"$FILES\"\ncat ~/given.txt")
				tokens := measure.Tokens(given, encoding)
				total[arm.Name] += tokens
				missing := []string{}
				for _, need := range is.Needs {
					if !strings.Contains(given, need) {
						missing = append(missing, need)
					}
				}
				if len(missing) == 0 {
					held[part+" "+arm.Name]++
				}
				if arm.Name == "html" && len(missing) > 0 {
					t.Errorf("%s: the side %s lost %q", task.ID, arm.Name, missing)
				}
				t.Logf("%s\t%s\t%d characters\t%d tokens\tnot found as written: %q", task.ID, arm.Name, len(given), tokens, missing)
			}
		}
	}
	t.Log("tokens in all:", total)
	t.Log("jobs whose text holds what the answer needs:", held, "of", asked)
}

const seed = `git init -q -b main . && git config user.name developer && git config user.email developer@example.com && git add -A -f && git commit -q -m Start`

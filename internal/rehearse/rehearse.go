// Package rehearse lets a test run the sessions of a plan with a played model, so that everything but the real one takes part.
package rehearse

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/versatile-sh/ai-tool-bench/internal/fakemodel"
	"github.com/versatile-sh/ai-tool-bench/internal/inputs"
	"github.com/versatile-sh/ai-tool-bench/internal/pairs"
	"github.com/versatile-sh/ai-tool-bench/internal/result"
	"github.com/versatile-sh/ai-tool-bench/internal/session"
)

const (
	noSignIn = "sk-ant-oat01-this-is-no-real-sign-in"
	player   = "fakemodel"
	mounted  = "fake"
)

// Program builds the played model and returns its file.
func Program(t *testing.T) string {
	t.Helper()
	name := filepath.Join(t.TempDir(), player)
	t.Setenv("CGO_ENABLED", "0")
	build := exec.CommandContext(t.Context(), "go", "build", "-o", name, "github.com/versatile-sh/ai-tool-bench/cmd/fakemodel")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	return name
}

// Loaded returns the plan with the played model in front of the agent, as a recording of Recorder has it.
func Loaded(t *testing.T, plan string) *session.Plan {
	t.Helper()
	p, err := session.Load(t.Context(), plan, inputs.Fetch)
	if err != nil {
		t.Fatal(err)
	}
	p.AgentInputs, p.Talk = append(p.AgentInputs, mounted), player+" /inputs/"+mounted+"/script.json /work/log.jsonl "+p.Talk
	return p
}

// Script is a model that runs each command as it was asked to, and then gives the answers that reply returns.
func Script(facts []pairs.Fact, usage fakemodel.Usage, wait int, reply func(pairs.Fact) string) fakemodel.Script {
	script := fakemodel.Script{}
	for _, one := range facts {
		input := map[string]any{"command": one.Command, "description": "look"}
		script.Turns = append(script.Turns,
			fakemodel.Turn{WaitMS: wait, Usage: usage, Blocks: []fakemodel.Block{{Type: "tool_use", Name: "Bash", Input: input}}},
			fakemodel.Turn{Usage: usage, Blocks: []fakemodel.Block{{Type: "text", Text: reply(one)}}})
	}
	return script
}

// Recorder records the sessions of a plan from Loaded into out, without the network and without a real sign-in.
func Recorder(t *testing.T, p *session.Plan, program, out string, script fakemodel.Script, size session.Size, now func() time.Time) *session.Recorder {
	t.Helper()
	fake := t.TempDir()
	raw, err := json.Marshal(script)
	binary, missing := os.ReadFile(program)
	if err := errors.Join(err, missing, os.WriteFile(filepath.Join(fake, "script.json"), raw, 0o600), os.WriteFile(filepath.Join(fake, player), binary, 0o755)); err != nil {
		t.Fatal(err)
	}
	t.Setenv(p.SignIn.Licence, noSignIn)
	return &session.Recorder{
		Plan: p, Size: size, Out: out, Log: &bytes.Buffer{}, Now: now, Offline: true, Engine: session.Containers,
		Busy:   func(context.Context) (float64, error) { return 0, nil },
		Lookup: func(name string) (string, bool) { return noSignIn, name == p.SignIn.Licence },
		Fetch: func(ctx context.Context, name string, in result.Input) (string, error) {
			if name == mounted {
				return fake, nil
			}
			return inputs.Fetch(ctx, name, in)
		},
	}
}

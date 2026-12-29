//go:build dry

package main

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/versatile-sh/ai-tool-bench/internal/fakemodel"
	"github.com/versatile-sh/ai-tool-bench/internal/inputs"
	"github.com/versatile-sh/ai-tool-bench/internal/result"
	"github.com/versatile-sh/ai-tool-bench/internal/sandbox"
	"github.com/versatile-sh/ai-tool-bench/internal/session"
)

const noSignIn = "sk-ant-oat01-this-is-no-real-sign-in"

// tested is the test to play; PLAY names another one than the newest.
func tested() string { return cmp.Or(os.Getenv("PLAY"), usual) }

func TestMain(m *testing.M) {
	sandbox.Limit(2)
	os.Exit(m.Run())
}

func fakeProgram(t *testing.T) string {
	t.Helper()
	name := filepath.Join(t.TempDir(), "fakemodel")
	build := exec.CommandContext(t.Context(), "go", "build", "-o", name, "github.com/versatile-sh/ai-tool-bench/cmd/fakemodel")
	build.Env = append(os.Environ(), "CGO_ENABLED=0")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	return name
}

// steps are the commands that the played model runs before its answer to each message.
func steps(task session.Task, facts []Message) [][]string {
	quoted := regexp.MustCompile("`([^`]+)`").FindAllStringSubmatch(strings.Join(append([]string{task.Prompt}, task.Then...), "\n"), -1)
	switch task.Group {
	case "code":
		return [][]string{{"grep -rn " + quoted[0][1] + " --include='*.go' ."}}
	case "change":
		return [][]string{{fmt.Sprintf(`grep -rlw %s . --exclude-dir=.git | xargs sed -i 's/\b%[1]s\b/%s/g'`, facts[0].From, facts[0].To)}}
	case "plain":
		return [][]string{{"grep -rn '" + facts[0].Questions[0].Answer + "' --include='*.go' . | head -3"}}
	case "commands":
		folder := regexp.MustCompile("Git track below `([^`]+)/`").FindStringSubmatch(task.Then[1])[1]
		searched := regexp.MustCompile("whole word `([^`]+)`").FindStringSubmatch(task.Then[0])[1]
		return [][]string{{"git log -n 60 upstream"}, {"git grep -nw " + searched + " -- '*.go'"}, {"git ls-files " + folder, "ls " + folder}}
	}
	return [][]string{nil}
}

func side(env map[string]string) string {
	if env["SETSUZOKU_HOME"] != "" {
		return "setsuzoku"
	}
	return "nothing"
}

func scripted(t *testing.T, task session.Task, rightly bool) fakemodel.Script {
	t.Helper()
	facts, script := messagesOf(t, task), fakemodel.Script{}
	todo := steps(task, facts)
	for n, m := range facts {
		reply := "Here it is.\n"
		for i, q := range m.Questions {
			answer := q.Answer
			if !rightly {
				answer = "no such thing here"
			}
			reply += fmt.Sprintf("\n%d: %s", i+1, answer)
		}
		if rightly || m.To == "" {
			for _, command := range todo[n] {
				script.Turns = append(script.Turns, fakemodel.Turn{Usage: fakemodel.Usage{Input: 9, Output: 40}, Blocks: []fakemodel.Block{{Type: "tool_use", Name: "Bash", Input: map[string]any{"command": command, "description": "look"}}}})
			}
		}
		script.Turns = append(script.Turns, fakemodel.Turn{Usage: fakemodel.Usage{Input: 9, Output: 40}, Blocks: []fakemodel.Block{{Type: "text", Text: reply}}})
	}
	return script
}

// spoken keeps, for each side of the last job, the first and the last request that reached the played model.
type spoken struct {
	mu   sync.Mutex
	logs map[string]string
}

func recorder(t *testing.T, program, out string, task string, script fakemodel.Script, heard *spoken) *session.Recorder {
	t.Helper()
	p, err := session.Load(t.Context(), "../"+tested()+".toml", inputs.Fetch)
	if err != nil {
		t.Fatal(err)
	}
	fake := t.TempDir()
	raw, err := json.Marshal(script)
	binary, missing := os.ReadFile(program)
	if err := errors.Join(err, missing, os.WriteFile(filepath.Join(fake, "script.json"), raw, 0o600), os.WriteFile(filepath.Join(fake, "fakemodel"), binary, 0o755)); err != nil {
		t.Fatal(err)
	}
	t.Setenv(p.SignIn.Licence, noSignIn)
	const call, played = "$BEFORE claude", "fakemodel /inputs/fake/script.json /work/log.jsonl $BEFORE claude"
	p.AgentInputs, p.Agent, p.Talk = append(p.AgentInputs, "fake"), strings.Replace(p.Agent, call, played, 1), strings.Replace(p.Talk, call, played, 1)
	return &session.Recorder{
		Plan: p, Size: session.Size{Runs: 1, Tasks: []string{task}, MaxTotalUSD: 6}, Out: out, Log: &bytes.Buffer{}, Now: time.Now, Offline: true,
		Engine: func(ctx context.Context, box sandbox.Box, command string, line func(time.Duration, []byte)) (int, error) {
			code, err := session.Containers(ctx, box, command, line)
			if log, missing := os.ReadFile(filepath.Join(box.Work, "log.jsonl")); missing == nil && strings.Contains(command, `{"aibench":"start"}`) {
				heard.mu.Lock()
				heard.logs[side(box.Env)] = string(log)
				heard.mu.Unlock()
			}
			return code, err
		},
		Busy:   func(context.Context) (float64, error) { return 0, nil },
		Lookup: func(name string) (string, bool) { return noSignIn, name == p.SignIn.Licence },
		Fetch: func(ctx context.Context, name string, in result.Input) (string, error) {
			if name == "fake" {
				return fake, nil
			}
			return inputs.Fetch(ctx, name, in)
		},
	}
}

func jobsToPlay(p *session.Plan) []string {
	if os.Getenv("ALL") != "" {
		return slices.Concat(p.Sizes["pilot"].Tasks, p.Sizes["final"].Tasks)
	}
	return p.Sizes["pilot"].Tasks
}

// Every job of the pilot, and with ALL every job, runs on both sides with a played model. No byte goes to a real one.
func TestDryEveryJobPassesWithTheRightAnswerOnBothSides(t *testing.T) {
	program, out, p := fakeProgram(t), t.TempDir(), loaded(t, tested())
	if kept := os.Getenv("KEEP"); kept != "" {
		out = kept
	}
	var last *session.Recorder
	var rec *session.Recording
	for _, id := range jobsToPlay(p) {
		task, heard := p.Queue[slices.IndexFunc(p.Queue, func(one session.Task) bool { return one.ID == id })], &spoken{logs: map[string]string{}}
		last = recorder(t, program, out, id, scripted(t, task, true), heard)
		var err error
		if rec, err = last.Record(t.Context()); err != nil {
			t.Fatalf("%s: %v: %s", id, err, last.Log)
		}
		sides := 0
		for _, row := range rec.Comparable() {
			if row.Task != id {
				continue
			}
			sides++
			if !row.Passed || !row.Correct {
				t.Errorf("%s, %s: not right: %+v %s", id, row.Arm, row.Checks, row.Unclear)
			}
		}
		if sides != 2 {
			t.Errorf("%s: %d sides", id, sides)
		}
		without, with := heard.logs["nothing"], heard.logs["setsuzoku"]
		if len(with) == 0 || tested() == whole && len(with) >= len(without) {
			t.Errorf("%s: %d characters reached the model without Setsuzoku and %d with it", id, len(without), len(with))
		}
		t.Logf("%s: %d and %d characters in all requests", id, len(without), len(with))
		if kept := os.Getenv("KEEP"); kept != "" {
			for side, log := range heard.logs {
				if err := os.WriteFile(filepath.Join(kept, id+"-"+side+".log"), []byte(log), 0o600); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
	pilot := last.Plan.Sizes["pilot"]
	look := last.Plan.Look(rec, pilot, last.Plan.Sizes["final"], nil)
	t.Logf("%+v", look)
	if err := look.Err(); err != nil {
		t.Error(err)
	}
}

func TestDryNoJobPassesWithAWrongAnswer(t *testing.T) {
	program, p := fakeProgram(t), loaded(t, tested())
	for _, id := range p.Sizes["pilot"].Tasks {
		task := p.Queue[slices.IndexFunc(p.Queue, func(one session.Task) bool { return one.ID == id })]
		rec, err := recorder(t, program, t.TempDir(), id, scripted(t, task, false), &spoken{logs: map[string]string{}}).Record(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		for _, row := range rec.Sessions {
			if row.Passed {
				t.Errorf("%s passed on the side %s", id, row.Arm)
			}
		}
	}
}

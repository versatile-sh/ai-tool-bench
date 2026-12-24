package reading

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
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

type heard struct {
	words string
	tools []string
}

func offline(t *testing.T, p *session.Plan, answer string) (rec *session.Recording, asked map[string][]heard) {
	t.Helper()
	fake := t.TempDir()
	build := exec.CommandContext(t.Context(), "go", "build", "-o", filepath.Join(fake, "fakemodel"), "github.com/versatile-sh/ai-tool-bench/cmd/fakemodel")
	build.Env = append(os.Environ(), "CGO_ENABLED=0")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	use := fakemodel.Usage{Input: 9, Output: 40}
	script, err := json.Marshal(fakemodel.Script{Turns: []fakemodel.Turn{
		{Usage: use, Blocks: []fakemodel.Block{{Type: "tool_use", Name: "Bash", MS: 100, Input: map[string]any{"command": "pwd; ls -A | wc -l; git status 2>&1 | head -c 23", "description": "look"}}}},
		{Usage: use, Blocks: []fakemodel.Block{{Type: "text", Text: answer}}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(fake, "script.json"), script, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv(p.SignIn.Licence, noSignIn)
	p.AgentInputs, p.Agent = append(p.AgentInputs, "fake"), "fakemodel /inputs/fake/script.json /work/log.jsonl "+p.Agent
	var mu sync.Mutex
	var log bytes.Buffer
	asked = map[string][]heard{}
	r := &session.Recorder{
		Plan: p, Size: session.Size{Runs: 1, MaxTotalUSD: 100}, Out: t.TempDir(), Log: &log, Now: time.Now, Offline: true,
		Busy:   func(context.Context) (float64, error) { return 0, nil },
		Lookup: func(name string) (string, bool) { return noSignIn, name == p.SignIn.Licence },
		Fetch: func(ctx context.Context, name string, in result.Input) (string, error) {
			if name == "fake" {
				return fake, nil
			}
			return inputs.Fetch(ctx, name, in)
		},
		Engine: func(ctx context.Context, box sandbox.Box, command string, line func(time.Duration, []byte)) (int, error) {
			code, err := session.Containers(ctx, box, command, line)
			raw, missing := os.ReadFile(filepath.Join(box.Work, "log.jsonl"))
			if missing != nil {
				return code, err
			}
			mu.Lock()
			defer mu.Unlock()
			bodies := []heard{}
			for text := range bytes.Lines(raw) {
				var seen fakemodel.Seen
				if err := json.Unmarshal(text, &seen); err != nil {
					return code, err
				}
				bodies = append(bodies, hear(t, seen.Body))
			}
			asked[filepath.Base(box.Work)] = bodies
			return code, err
		},
	}
	if rec, err = r.Record(t.Context()); err != nil {
		t.Fatalf("%v: %s", err, log.String())
	}
	return rec, asked
}

func hear(t *testing.T, body []byte) heard {
	t.Helper()
	var request struct {
		Messages []struct{ Content any } `json:"messages"`
		Tools    []struct{ Name string } `json:"tools"`
	}
	if err := json.Unmarshal(body, &request); err != nil {
		t.Error(err)
	}
	out := []string{}
	var walk func(any)
	walk = func(value any) {
		switch value := value.(type) {
		case string:
			out = append(out, value)
		case []any:
			for _, each := range value {
				walk(each)
			}
		case map[string]any:
			walk(value["text"])
			walk(value["content"])
		}
	}
	for _, message := range request.Messages {
		walk(message.Content)
	}
	names := []string{}
	for _, tool := range request.Tools {
		names = append(names, tool.Name)
	}
	return heard{words: strings.Join(out, "\n"), tools: names}
}

func one(t *testing.T, part, job string) (*session.Plan, session.Task) {
	t.Helper()
	p := chosen(t, part)
	p.Queue = slices.DeleteFunc(slices.Clone(p.Queue), func(task session.Task) bool { return task.ID != job })
	if len(p.Queue) != 1 {
		t.Fatalf("%s has %d jobs with the name %s", part, len(p.Queue), job)
	}
	return p, p.Queue[0]
}

func requestsOf(asked map[string][]heard, row session.Row) (bodies []heard) {
	for name, all := range asked {
		if strings.HasPrefix(name, row.Task+"-"+row.Arm+"-") {
			bodies = all
		}
	}
	return bodies
}

func TestTheModelReceivesTheTextOfItsSideAndNothingElse(t *testing.T) {
	for part, job := range map[string]string{"html-to-markdown": "docs-just-2", "toon": "data-trivy-2"} {
		t.Run(part, func(t *testing.T) {
			p, task := one(t, part, job)
			is := factOf(t, task)
			dir, texts := workspace(t, p, task), map[string]string{}
			for _, arm := range p.Arms {
				texts[arm.Name] = strings.TrimSpace(given(t, p, arm, task, dir))
			}
			rec, asked := offline(t, p, is.Right[0])
			if len(rec.Comparable()) != len(p.Arms) {
				t.Fatalf("%d of %d sessions can be compared", len(rec.Comparable()), len(p.Arms))
			}
			for _, row := range rec.Sessions {
				bodies := slices.DeleteFunc(requestsOf(asked, row), func(one heard) bool { return len(one.tools) == 0 })
				if !row.Passed || len(bodies) != 2 {
					t.Fatalf("%s: passed %t with %d requests", row.Arm, row.Passed, len(bodies))
				}
				for arm, text := range texts {
					if strings.Contains(bodies[0].words, text) != (arm == row.Arm) {
						t.Errorf("the model of %s reads the text of %s: %t", row.Arm, arm, arm != row.Arm)
					}
				}
				if !strings.Contains(bodies[0].words, task.Requests[0].Text) {
					t.Errorf("%s: the request is missing", row.Arm)
				}
				if seen := bodies[1].words; !strings.Contains(seen, "/home/dev/chat\n0\nfatal: not a git reposi") || strings.Contains(seen, "/work/repo") {
					t.Errorf("%s: the agent sees the original: %s", row.Arm, seen[max(0, len(seen)-400):])
				}
			}
		})
	}
}

// With a shell the agent could fetch the text from the network, so the side without the text has no tools.
func TestWithoutItsTextTheModelHasTheQuestionAndNoTools(t *testing.T) {
	for part, job := range map[string]string{"memory": "docs-just-2", "memory-data": "data-trivy-2"} {
		t.Run(part, func(t *testing.T) {
			p, task := one(t, part, job)
			text := strings.TrimSpace(given(t, p, p.Arms[0], task, workspace(t, p, task)))
			rec, asked := offline(t, p, factOf(t, task).Right[0])
			if len(rec.Comparable()) != 2 {
				t.Fatalf("%d of 2 sessions can be compared", len(rec.Comparable()))
			}
			for _, row := range rec.Sessions {
				all, with := requestsOf(asked, row), row.Arm == p.Arms[0].Name
				question := slices.IndexFunc(all, func(one heard) bool { return strings.Contains(one.words, task.Requests[0].Text) })
				if question < 0 {
					t.Fatalf("%s: the question is in none of %d requests", row.Arm, len(all))
				}
				if has := strings.Contains(all[question].words, text); has != with {
					t.Errorf("%s: the model has the text: %t", row.Arm, has)
				}
				if tools := all[question].tools; slices.Contains(tools, "Bash") != with || slices.Contains(tools, "WebFetch") {
					t.Errorf("%s: the model may use %q", row.Arm, tools)
				}
				if !with && slices.ContainsFunc(all, func(one heard) bool { return len(one.tools) > 0 || strings.Contains(one.words, text) }) {
					t.Errorf("%s: a request has the text or a tool", row.Arm)
				}
			}
		})
	}
}

package main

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
	"github.com/versatile-sh/ai-tool-bench/internal/measure"
	"github.com/versatile-sh/ai-tool-bench/internal/result"
	"github.com/versatile-sh/ai-tool-bench/internal/sandbox"
	"github.com/versatile-sh/ai-tool-bench/internal/session"
)

func loaded(t *testing.T) *session.Plan {
	t.Helper()
	if testing.Short() {
		t.Skip("needs containers and pinned downloads")
	}
	if err := sandbox.Prepare(t.Context()); err != nil {
		t.Fatal(err)
	}
	if err := sandbox.Pin(os.Getenv("PROCESSORS"), 2); err != nil {
		t.Fatal(err)
	}
	p, err := session.Load(t.Context(), filepath.Join("..", "..", "sessions", "graphify.toml"), inputs.Fetch)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func input(t *testing.T, p *session.Plan, name string) string {
	t.Helper()
	dir, err := inputs.Fetch(t.Context(), name, p.Inputs[name].Pin())
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

func latest(t *testing.T, body json.RawMessage) string {
	t.Helper()
	var asked struct {
		Messages []struct {
			Role    string          `json:"role"`
			Content json.RawMessage `json:"content"`
		} `json:"messages"`
	}
	if err := json.Unmarshal(body, &asked); err != nil || len(asked.Messages) == 0 {
		t.Fatalf("a request without messages: %v", err)
	}
	out := ""
	for _, m := range asked.Messages {
		if out += string(m.Content); m.Role == "assistant" {
			out = ""
		}
	}
	return out
}

func use(name string, in map[string]any) fakemodel.Block {
	return fakemodel.Block{Type: "tool_use", Name: name, Input: in, MS: 50}
}

func rehearse(t *testing.T, p *session.Plan, script fakemodel.Script) (*session.Recording, map[string][]string) {
	t.Helper()
	fake := t.TempDir()
	build := exec.CommandContext(t.Context(), "go", "build", "-o", filepath.Join(fake, "fakemodel"), "github.com/versatile-sh/ai-tool-bench/cmd/fakemodel")
	build.Env = append(os.Environ(), "CGO_ENABLED=0")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	t.Setenv("CLAUDE_CODE_OAUTH_TOKEN", "sk-ant-oat01-marker-of-a-test-0001")
	raw, err := json.Marshal(script)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(fake, "script.json"), raw, 0o600); err != nil {
		t.Fatal(err)
	}
	p.AgentInputs = append(p.AgentInputs, "fake")
	p.Agent = "fakemodel /inputs/fake/script.json /work/log.jsonl " + p.Agent
	var lock sync.Mutex
	asked, log := map[string][]string{}, &bytes.Buffer{}
	r := &session.Recorder{
		Plan: p, Size: session.Size{Runs: 1, MaxTotalUSD: 100}, Out: t.TempDir(), Log: log, Now: time.Now, Offline: true,
		Lookup: os.LookupEnv, Each: 2, Busy: func(context.Context) (float64, error) { return 0, nil },
		Fetch: func(ctx context.Context, name string, in result.Input) (string, error) {
			if name == "fake" {
				return fake, nil
			}
			return inputs.Fetch(ctx, name, in)
		},
		Engine: func(ctx context.Context, box sandbox.Box, command string, line func(time.Duration, []byte)) (int, error) {
			code, err := session.Containers(ctx, box, command, line)
			raw, missing := os.ReadFile(filepath.Join(box.Work, "log.jsonl"))
			lock.Lock()
			defer lock.Unlock()
			if name := filepath.Base(box.Work); missing == nil && asked[name] == nil {
				for text := range bytes.Lines(raw) {
					var seen fakemodel.Seen
					if json.Unmarshal(text, &seen) == nil && seen.Main {
						asked[name] = append(asked[name], string(seen.Body))
					}
				}
			}
			return code, err
		},
	}
	if _, err := r.Record(t.Context()); err != nil {
		t.Fatalf("%v\n%s", err, log)
	}
	rec, err := p.Read(r.Out)
	if err != nil {
		t.Fatal(err)
	}
	return rec, asked
}

func TestTheAgentCanAskTheMapAndTheControlAddsAsMuchText(t *testing.T) {
	p := loaded(t)
	p.Queue = slices.DeleteFunc(p.Queue, func(one session.Task) bool { return one.ID != "vue-path" })
	thinking := fakemodel.Block{Type: "thinking", Text: "ask first", MS: 300}
	rec, asked := rehearse(t, p, fakemodel.Script{Turns: []fakemodel.Turn{
		{WaitMS: 200, Blocks: []fakemodel.Block{thinking, use("Bash", map[string]any{"command": "rg -n toRawType src", "description": "look"})}},
		{Blocks: []fakemodel.Block{use("Bash", map[string]any{"command": "graphify callers toRawType || echo none; git status --short; git log --oneline | wc -l", "description": "ask"})}},
		{Blocks: []fakemodel.Block{thinking, use("Read", map[string]any{"file_path": "/work/repo/src/shared/util.ts"})}},
		{Blocks: []fakemodel.Block{{Type: "text", Text: "`validateProp` calls `assertProp`, that calls `getInvalidTypeMessage`, and that calls `toRawType`.", MS: 100}}},
	}})
	if len(rec.Comparable()) != len(p.Arms) {
		t.Fatalf("%d of %d sessions can be compared", len(rec.Comparable()), len(p.Arms))
	}
	size := map[string][]int{}
	for _, row := range rec.Sessions {
		var requests []string
		for name, all := range asked {
			if strings.HasPrefix(name, row.Task+"-"+row.Arm+"-") {
				requests = all
			}
		}
		if len(requests) != 4 || !row.Passed || row.Request == nil || row.Request.ID != "1" {
			t.Fatalf("%s: %d requests, %+v", row.Arm, len(requests), row)
		}
		first := requests[0]
		search, lookup, read := latest(t, json.RawMessage(requests[1])), latest(t, json.RawMessage(requests[2])), latest(t, json.RawMessage(requests[3]))
		for _, text := range []string{first, search, read} {
			size[row.Arm] = append(size[row.Arm], measure.Tokens(text, "o200k_base"))
		}
		for _, one := range []struct{ text, where, arm string }{
			{"graphify", first, "graphify"},
			{"This project has a knowledge graph", first, "graphify"},
			{"Use for any question about a codebase", first, "graphify"},
			{"graphify query", search, "graphify"},
			{"Reading a file directly works best", read, "graphify"},
			{"src/core/util/props.ts:219  getInvalidTypeMessage()", lookup, "graphify"},
			{"The level of the sea", first, "same-length"},
			{"A buoy floats", first, "same-length"},
			{"A chart is a map", search, "same-length"},
			{"The range of a light", read, "same-length"},
		} {
			if strings.Contains(one.where, one.text) != (row.Arm == one.arm) {
				t.Errorf("%s: %q is there: %t", row.Arm, one.text, row.Arm != one.arm)
			}
		}
		if strings.Contains(lookup, "?? ") || strings.Contains(lookup, " M ") {
			t.Errorf("%s has a changed tree: %s", row.Arm, lookup)
		}
	}
	plain, same, tool := size["no-tool"], size["same-length"], size["graphify"]
	t.Logf("tokens of the first request, with a search, with a read: %v", size)
	for i, most := range []int{20, 8, 8} {
		added, wanted := same[i]-plain[i], tool[i]-plain[i]
		if wanted < 100 || max(added-wanted, wanted-added)*most > wanted {
			t.Errorf("place %d: the control adds %d tokens and Graphify adds %d", i, added, wanted)
		}
	}
	for _, waited := range []int64{0, time.Hour.Microseconds()} {
		for i := range rec.Sessions {
			rec.Sessions[i].Wait = &session.Wait{OthersUS: waited, AnyUS: waited}
		}
		for _, row := range rec.Measures() {
			timed := row.ModelMS != nil && row.TotalMS != nil && row.PhaseWorkingMS != nil
			if row.ModelTimesLeftOut != (waited > 0) || timed == row.ModelTimesLeftOut || row.CostUSD == nil || row.Steps != 4 || row.ToolCalls != 3 {
				t.Errorf("after a wait of %d ms a measure is missing: %+v", waited/1000, row)
			}
		}
	}
}

func TestEveryQuestionHasAnAnswerThatPassesAndTwoThatFail(whole *testing.T) {
	whole.Parallel()
	p := loaded(whole)
	var lock sync.Mutex
	start := map[string]string{}
	for _, task := range p.Queue {
		whole.Run(task.ID, func(t *testing.T) {
			t.Parallel()
			source := input(t, p, task.Repo)
			lock.Lock()
			if start[task.Repo] == "" {
				dir := whole.TempDir()
				if err := p.Workspace(t.Context(), session.Containers, map[string]string{}, source, dir); err != nil {
					t.Error(err)
				}
				start[task.Repo] = dir
			}
			before := start[task.Repo]
			lock.Unlock()
			for name, right := range map[string]bool{"reply.txt": true, "wrong-reply.txt": false, "wrong-2-reply.txt": false} {
				work := t.TempDir()
				if out, err := exec.CommandContext(t.Context(), "cp", "-a", before+"/.", work).CombinedOutput(); err != nil {
					t.Fatalf("%v: %s", err, out)
				}
				reply, err := os.ReadFile(filepath.Join(task.Dir, name))
				if err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(work, "reply.txt"), reply, 0o600); err != nil {
					t.Fatal(err)
				}
				in := map[string]string{"go": input(t, p, "go"), "source": source}
				got, err := p.Check(t.Context(), session.Containers, in, task, work)
				if err != nil {
					t.Fatal(err)
				}
				if got.Broken != "" || got.Correct() != right {
					t.Errorf("%s: right is %t, broken %q\n%s", name, got.Correct(), got.Broken, got.Output)
				}
			}
		})
	}
}

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/versatile-sh/ai-tool-bench/internal/earlier"
	"github.com/versatile-sh/ai-tool-bench/internal/fakemodel"
	"github.com/versatile-sh/ai-tool-bench/internal/inputs"
	"github.com/versatile-sh/ai-tool-bench/internal/result"
	"github.com/versatile-sh/ai-tool-bench/internal/sandbox"
	"github.com/versatile-sh/ai-tool-bench/internal/session"
)

const (
	job    = "found-zero-divisor"
	marker = "sk-ant-oat01-marker-of-the-licence-0001"
	noted  = "DivRound, QuoRem and Mod follow TryDiv. This line is the note."
	asking = "NewFromString, can that panic too"

	client = `#!/bin/sh
case "$*" in
--version) exec /inputs/claude/claude "$@" ;;
*"Leave out ideas of yours"*) script=second ;;
*--input-format*|*--fork-session*) script=old ;;
*) script=new ;;
esac
[ -z "$ANTHROPIC_BASE_URL" ] || exec /inputs/claude/claude "$@"
exec /inputs/fake/fakemodel /inputs/fake/$script.json /work/log.jsonl /inputs/claude/claude "$@"
`
	writes = `cat >>decimal.go <<'END'

// TryDiv is Div with an error.
func (d Decimal) TryDiv(d2 Decimal) (Decimal, error) {
	return d.Div(d2), nil
}
END
go build ./... && ls -la && date`
	looks = `git log --format=%s | cat; git status --short; cat *.go | sha256sum; echo new >NEW.txt`
)

func calls(name string, input map[string]any) fakemodel.Turn {
	return fakemodel.Turn{Usage: fakemodel.Usage{Input: 10, Output: 10}, Blocks: []fakemodel.Block{{Type: "tool_use", Name: name, Input: input}}}
}

func runs(command string) fakemodel.Turn {
	return calls("Bash", map[string]any{"command": command, "description": "look"})
}

func says(text string) fakemodel.Turn {
	return fakemodel.Turn{Usage: fakemodel.Usage{Input: 10, Output: 10}, Blocks: []fakemodel.Block{{Type: "thinking", Text: "let me see"}, {Type: "text", Text: text}}}
}

type kitchen struct {
	plan string
	fake string
	mu   sync.Mutex
	seen map[string][]fakemodel.Seen
}

func open(t *testing.T) *kitchen {
	t.Helper()
	dir := t.TempDir()
	k := &kitchen{plan: filepath.Join(dir, "sessions", "memory", "plan.toml"), fake: filepath.Join(dir, "fake"), seen: map[string][]fakemodel.Seen{}}
	for _, name := range []string{"memory", "lib", "promised"} {
		if err := os.CopyFS(filepath.Join(dir, "sessions", name), os.DirFS(filepath.Join("..", "..", "sessions", name))); err != nil {
			t.Fatal(err)
		}
	}
	recorded, err := filepath.Glob(filepath.Join(filepath.Dir(k.plan), "tasks", "*", earlier.Folder))
	again, wrong := filepath.Glob(filepath.Join(filepath.Dir(k.plan), "again", "tasks", "*", earlier.Folder))
	if err := errors.Join(err, wrong); err != nil {
		t.Fatal(err)
	}
	for _, old := range slices.Concat(recorded, again) {
		if _, err := os.Stat(filepath.Join(old, earlier.Changed)); err == nil {
			if err := os.Remove(filepath.Join(filepath.Dir(old), earlier.Start)); err != nil {
				t.Fatal(err)
			}
		}
		if err := os.RemoveAll(old); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(k.fake, 0o755); err != nil {
		t.Fatal(err)
	}
	return k
}

func (k *kitchen) edit(t *testing.T, changes ...string) {
	t.Helper()
	raw, err := os.ReadFile(k.plan)
	if err != nil {
		t.Fatal(err)
	}
	for pair := range slices.Chunk(changes, 2) {
		if bytes.Count(raw, []byte(pair[0])) != 1 {
			t.Fatalf("the plan must have %q once", pair[0])
		}
		raw = bytes.ReplaceAll(raw, []byte(pair[0]), []byte(pair[1]))
	}
	if err := os.WriteFile(k.plan, raw, 0o600); err != nil {
		t.Fatal(err)
	}
}

func (k *kitchen) script(t *testing.T, name string, turns ...fakemodel.Turn) {
	t.Helper()
	raw, err := json.Marshal(fakemodel.Script{Turns: turns})
	if err := errors.Join(err, os.WriteFile(filepath.Join(k.fake, name), raw, 0o600)); err != nil {
		t.Fatal(err)
	}
}

func (k *kitchen) fetch(ctx context.Context, name string, pin result.Input) (string, error) {
	if name == "fake" {
		return k.fake, nil
	}
	return inputs.Fetch(ctx, name, pin)
}

func (k *kitchen) engine(ctx context.Context, box sandbox.Box, command string, line func(time.Duration, []byte)) (int, error) {
	code, err := session.Containers(ctx, box, command, line)
	k.mu.Lock()
	defer k.mu.Unlock()
	raw, missing := os.ReadFile(filepath.Join(box.Work, "log.jsonl"))
	if missing != nil {
		return code, err
	}
	name, all := filepath.Base(box.Work), []fakemodel.Seen{}
	for text := range bytes.Lines(raw) {
		var seen fakemodel.Seen
		if err := json.Unmarshal(text, &seen); err != nil {
			return code, err
		}
		if seen.Main {
			all = append(all, seen)
		}
	}
	if command == talk {
		name = "talk"
	}
	k.seen[name] = all
	return code, err
}

func played(t *testing.T, plan string) *kitchen {
	t.Helper()
	if testing.Short() {
		t.Skip("needs containers and the real client")
	}
	t.Setenv("CLAUDE_CODE_OAUTH_TOKEN", marker)
	k := open(t)
	k.plan = filepath.Join(filepath.Dir(k.plan), plan)
	build := exec.CommandContext(t.Context(), "go", "build", "-o", filepath.Join(k.fake, "fakemodel"), "github.com/versatile-sh/ai-tool-bench/cmd/fakemodel")
	build.Env = append(os.Environ(), "CGO_ENABLED=0")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	if err := os.WriteFile(filepath.Join(k.fake, "claude"), []byte(client), 0o755); err != nil {
		t.Fatal(err)
	}
	k.edit(t, `agent_inputs = ["claude", "go"]`, `agent_inputs = ["fake", "claude", "go"]`,
		`reach = ["api.anthropic.com:443"]`, `reach = ["127.0.0.1:9"]`,
		"[inputs.claude]\n", "[inputs.fake]\nkind = \"file\"\nurl = \"none\"\nsha256 = \""+strings.Repeat("0", 64)+"\"\n\n[inputs.claude]\n")
	return k
}

func TestATalkIsRecordedOnceAndEverySideStartsFromItsPart(t *testing.T) {
	k := played(t, "plan.toml")
	k.script(t, "old.json",
		runs("grep -n 'decimal division by 0' *.go"), says("Div panics. There is no way with an error yet."),
		says("NewFromString gives an error and never panics."),
		runs(writes), says("These panic: Div, DivRound, QuoRem, Mod. TryDiv is written."),
		calls("Write", map[string]any{"file_path": "/home/dev/.claude/projects/-work-repo/memory/MEMORY.md", "content": noted + "\n"}), says("I will remember it."))
	k.script(t, "new.json",
		calls("ToolSearch", map[string]any{"query": "select:mcp__ai-memory__memory_query", "max_results": 3}),
		calls("mcp__ai-memory__memory_query", map[string]any{"query": "can NewFromString panic with files of customers"}),
		runs(looks), says("Done."), says("Nobody gets here."), says("The old session went on."))
	log, r := &bytes.Buffer{}, &recorder{engine: k.engine, fetch: k.fetch, lookup: os.LookupEnv, aside: t.TempDir()}
	if err := run(t.Context(), []string{"-plan", k.plan, "-job", job, "-yes"}, log, r); err != nil {
		t.Fatalf("%v\n%s", err, log)
	}
	t.Log(log)
	for _, part := range []func(*testing.T){k.recorded, k.sides} {
		if part(t); t.Failed() {
			t.FailNow()
		}
	}
	k.refuses(t, "a command prints something else", "and is now", func(files map[string][]byte, _ *session.Arm) {
		for name, raw := range files {
			files[name] = bytes.Replace(raw, []byte("panic(\\\"decimal division"), []byte("panic(\\\"decimal multiplication"), 1)
		}
	})
	k.refuses(t, "its hooks are missing", "the store has not this request", func(_ map[string][]byte, arm *session.Arm) {
		arm.Install = strings.Replace(arm.Install, "ai-memory install-hooks --agent claude-code --apply\n", "", 1)
	})
}

func TestAResultThatWasTooLargeForTheClientIsHandedOverAsOnThatDay(t *testing.T) {
	k := played(t, "plan.toml")
	k.script(t, "old.json",
		runs("grep -n 'decimal division by 0' *.go"), says("Div panics. There is no way with an error yet."),
		runs("seq -w 1 9000"), says("NewFromString gives an error and never panics."),
		runs(writes), says("These panic: Div, DivRound, QuoRem, Mod. TryDiv is written."),
		calls("Write", map[string]any{"file_path": "/home/dev/.claude/projects/-work-repo/memory/MEMORY.md", "content": noted + "\n"}), says("I will remember it."))
	log, r := &bytes.Buffer{}, &recorder{engine: k.engine, fetch: k.fetch, lookup: os.LookupEnv, aside: t.TempDir()}
	if err := run(t.Context(), []string{"-plan", k.plan, "-job", job, "-yes"}, log, r); err != nil {
		t.Fatalf("%v\n%s", err, log)
	}
	files, err := earlier.Files(filepath.Join(filepath.Dir(k.plan), "tasks", job, earlier.Folder))
	if err != nil {
		t.Fatal(err)
	}
	kept := 0
	for name, raw := range files {
		if strings.HasSuffix(name, ".jsonl") {
			kept += bytes.Count(raw, []byte(`"persistedOutputPath"`))
		}
	}
	if kept != 1 {
		t.Errorf("the client put %d results aside as too large, and the talk has to have one", kept)
	}
}

func TestTheClientTakesTheGateToTheModelAndAsksForNobodyElse(t *testing.T) {
	if testing.Short() {
		t.Skip("needs containers and the real client")
	}
	t.Setenv("CLAUDE_CODE_OAUTH_TOKEN", marker)
	p, err := session.Load(t.Context(), filepath.Join("..", "..", "sessions", "memory", "plan.toml"), inputs.Fetch)
	if err != nil {
		t.Fatal(err)
	}
	program, err := inputs.Fetch(t.Context(), "claude", p.Inputs["claude"].Pin())
	if err != nil {
		t.Fatal(err)
	}
	gate, err := sandbox.OpenGate(t.Context(), "127.0.0.1:9")
	if err != nil {
		t.Fatal(err)
	}
	env := maps.Clone(p.Env)
	env["PROMPT"], env["MODEL"], env["MAX_USD"] = "Hello", p.Model, "1"
	box := sandbox.Box{Gate: gate, Inputs: map[string]string{"claude": program}, Path: []string{"/inputs/claude"}, Work: t.TempDir(), Env: env, PassEnv: []string{"CLAUDE_CODE_OAUTH_TOKEN"}, Timeout: 2 * time.Minute}
	said, _, err := box.Run(t.Context(), "cd /work && timeout 40 "+strings.TrimSpace(p.Agent), "")
	asked := slices.Sorted(maps.Keys(gate.Refused()))
	if err := errors.Join(err, gate.Close(t.Context())); err != nil {
		t.Error(err)
	}
	if !slices.Equal(asked, p.Reach) {
		t.Errorf("the client asked the gate for %q, and the plan opens %q:\n%s", asked, p.Reach, said)
	}
}

func (k *kitchen) refuses(t *testing.T, what, says string, change func(map[string][]byte, *session.Arm)) {
	t.Helper()
	p, err := session.Load(t.Context(), k.plan, k.fetch)
	if err != nil {
		t.Fatal(err)
	}
	task := p.Queue[slices.IndexFunc(p.Queue, func(one session.Task) bool { return one.ID == job })]
	p.Arms = slices.DeleteFunc(p.Arms, func(arm session.Arm) bool { return arm.Name != "ai-memory" })
	files, err := earlier.Files(filepath.Join(task.Dir, earlier.Folder))
	if err != nil {
		t.Fatal(err)
	}
	change(files, &p.Arms[0])
	guard, err := session.NewGuard(nil, os.LookupEnv)
	if err != nil {
		t.Fatal(err)
	}
	r := &recorder{plan: p, engine: k.engine, fetch: k.fetch, guard: guard}
	if err := r.rehearse(t.Context(), task, files); err == nil || !strings.Contains(err.Error(), says) {
		t.Errorf("%s, and a session starts: %v", what, err)
	}
}

func (k *kitchen) recorded(t *testing.T) {
	t.Helper()
	dir := filepath.Join(filepath.Dir(k.plan), "tasks", job)
	files, err := earlier.Files(filepath.Join(dir, earlier.Folder))
	if err != nil {
		t.Fatal(err)
	}
	start, err := os.ReadFile(filepath.Join(dir, earlier.Start))
	if err != nil || !bytes.Equal(start, files[earlier.Changed]) || !bytes.Contains(start, []byte("TryDiv is Div with an error")) {
		t.Errorf("the change of the talk is\n%s\nand the job starts with\n%s\n%v", files[earlier.Changed], start, err)
	}
	if got := string(files[earlier.Memory+"/MEMORY.md"]); got != noted+"\n" {
		t.Errorf("the note is %q", got)
	}
	var about earlier.About
	if err := json.Unmarshal(files[earlier.Kept], &about); err != nil || about.Model != "claude-sonnet-5-6" || about.Agent != "2.1.357" || !costs(about.TalkUSD, 5) || !costs(about.NoteUSD, 2) || len(about.Before) > 0 {
		t.Errorf("about.json says %+v, %v", about, err)
	}
	transcripts := 0
	for name, raw := range files {
		if strings.HasSuffix(name, ".jsonl") {
			transcripts++
			if text := string(raw); !strings.Contains(text, asking) || strings.Contains(text, reminder) {
				t.Errorf("%s is not the talk alone", name)
			}
		}
	}
	if transcripts != 1 {
		t.Errorf("the talk has %d transcripts", transcripts)
	}
	asked := k.seen["talk"]
	if len(asked) != 7 {
		t.Fatalf("the client asked %d times, and the script has 7 turns", len(asked))
	}
	for i, one := range asked {
		if told := bytes.Contains(one.Body, []byte("file-based memory at `/home/dev/.claude/projects/-work-repo/memory/`")); told != (i >= 5) {
			t.Errorf("turn %d, where the first five are the talk and the last two the note, knows the memory of the agent: %t", i+1, told)
		}
	}
}

func (k *kitchen) sides(t *testing.T) {
	t.Helper()
	p, err := session.Load(t.Context(), k.plan, k.fetch)
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Choose("found"); err != nil {
		t.Fatal(err)
	}
	log := &bytes.Buffer{}
	r := &session.Recorder{Plan: p, Size: p.Sizes["pilot"], Out: t.TempDir(), Engine: k.engine, Fetch: k.fetch,
		Lookup: os.LookupEnv, Log: log, Now: time.Now, Busy: func(context.Context) (float64, error) { return 0, nil }, JudgeLater: true}
	rec, err := r.Record(t.Context())
	if err != nil {
		t.Fatalf("%v\n%s", err, log)
	}
	t.Log(log)
	if len(rec.Starts[0].Refused) > 0 {
		t.Errorf("the client also asked for %v", rec.Starts[0].Refused)
	}
	if len(rec.Sessions) != len(p.Arms) {
		t.Errorf("the pilot of a part has %d sessions for %d sides", len(rec.Sessions), len(p.Arms))
	}
	has := map[string][3]bool{"nothing": {}, "own-memory": {}, "ai-memory": {true, false, true}, "old-session": {true, true, true}}
	asked, found := [3]string{"decimal division by 0", asking, "always Try before the name"}, map[string]string{}
	for _, row := range rec.Sessions {
		seen := k.seen[job+"-"+row.Arm+"-1-1"]
		if row.Status != session.Ended || row.BesideGone || len(seen) == 0 {
			t.Errorf("%s: %s %s, the server is gone: %t, %d requests", row.Arm, row.Status, row.Detail, row.BesideGone, len(seen))
			continue
		}
		if used := row.Models[p.Model]; used != (session.Tokens{Input: 10 * len(seen), Output: 10 * len(seen)}) || !costs(*row.CostUSD, len(seen)) || !costs(*row.ReportedCostUSD, len(seen)) {
			t.Errorf("%s: %d requests used %+v, $%f as we count and $%f as the client does", row.Arm, len(seen), used, *row.CostUSD, *row.ReportedCostUSD)
		}
		first := string(seen[0].Body)
		for i, words := range asked {
			if strings.Contains(first, words) != has[row.Arm][i] {
				t.Errorf("%s: the first request of the new session has request %d of the old one: %t", row.Arm, i+1, !has[row.Arm][i])
			}
		}
		if strings.Contains(first, noted) != (row.Arm == "own-memory") {
			t.Errorf("%s: the note of Claude is in the first request, or it is missing", row.Arm)
		}
		if tool := strings.Contains(first, "mcp__ai-memory__memory_query"); tool != (row.Arm == "ai-memory") {
			t.Errorf("%s: it knows the tools of ai-memory: %t", row.Arm, tool)
		}
		if row.Arm == "old-session" {
			if row.Reply != "The old session went on." {
				t.Errorf("%s answered %q", row.Arm, row.Reply)
			}
			continue
		}
		if len(seen) != 4 {
			t.Errorf("%s: %d requests, the script has 4", row.Arm, len(seen))
			continue
		}
		if answer := strings.Contains(strings.NewReplacer("<mark>", "", "</mark>", "").Replace(last(t, seen[2])), asking); answer != (row.Arm == "ai-memory") {
			t.Errorf("%s: a search finds the second request: %t", row.Arm, answer)
		}
		found[row.Arm] = last(t, seen[3])
	}
	if len(found) != 3 || found["nothing"] != found["own-memory"] || found["nothing"] != found["ai-memory"] || !strings.Contains(found["nothing"], "change") {
		t.Errorf("the sides find different projects: %q", found)
	}
}

func costs(usd float64, turns int) bool {
	return math.Abs(usd-float64(turns)*(10*2+10*10)/1e6) < 1e-9
}

func last(t *testing.T, seen fakemodel.Seen) string {
	t.Helper()
	var body struct {
		Messages []struct {
			Content json.RawMessage `json:"content"`
		} `json:"messages"`
	}
	if err := json.Unmarshal(seen.Body, &body); err != nil {
		t.Fatal(err)
	}
	for _, message := range slices.Backward(body.Messages) {
		var blocks []struct {
			Type    string `json:"type"`
			Content any    `json:"content"`
		}
		if json.Unmarshal(message.Content, &blocks) != nil {
			continue
		}
		for _, block := range slices.Backward(blocks) {
			if block.Type == "tool_result" {
				return fmt.Sprint(block.Content)
			}
		}
	}
	return ""
}

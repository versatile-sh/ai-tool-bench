package session

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"maps"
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
)

var markers = map[string]string{
	"CLAUDE_CODE_OAUTH_TOKEN": "sk-ant-oat01-marker-of-the-licence-0001",
	"ANTHROPIC_API_KEY":       "sk-ant-api03-marker-of-the-key-0002",
	"ANTHROPIC_AUTH_TOKEN":    "marker-of-another-token-0003",
}

type offline struct {
	*Recorder
	log      bytes.Buffer
	mu       sync.Mutex
	seen     map[string][]fakemodel.Seen
	commands []string
}

var fakeBinary = sync.OnceValues(func() (string, error) {
	path := filepath.Join(seedRoot, "fakemodel")
	build := exec.Command("go", "build", "-o", path, "github.com/versatile-sh/ai-tool-bench/cmd/fakemodel")
	build.Env = append(os.Environ(), "CGO_ENABLED=0")
	out, err := build.CombinedOutput()
	if err != nil {
		err = errors.Join(err, errors.New(string(out)))
	}
	return path, err
})

func realClient(t *testing.T, p *Plan, script fakemodel.Script, extra map[string]string) *offline {
	t.Helper()
	for name, value := range markers {
		t.Setenv(name, value)
	}
	binary, err := fakeBinary()
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(script)
	if err != nil {
		t.Fatal(err)
	}
	fake := t.TempDir()
	extra = maps.Clone(extra)
	if extra == nil {
		extra = map[string]string{}
	}
	extra["script.json"] = string(raw)
	for name, text := range extra {
		if err := os.WriteFile(filepath.Join(fake, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	program, err := os.ReadFile(binary)
	if err := errors.Join(err, os.WriteFile(filepath.Join(fake, "fakemodel"), program, 0o755)); err != nil {
		t.Fatal(err)
	}
	p.AgentInputs = append(p.AgentInputs, "fake")
	p.Agent = "fakemodel /inputs/fake/script.json /work/log.jsonl " + p.Agent
	o := &offline{seen: map[string][]fakemodel.Seen{}}
	o.Recorder = &Recorder{
		Plan: p, Size: Size{Runs: 1, MaxTotalUSD: 100}, Out: t.TempDir(), Log: &o.log, Now: time.Now, Lookup: os.LookupEnv, Offline: true, Busy: quiet,
		Fetch: func(ctx context.Context, name string, in result.Input) (string, error) {
			if name == "fake" {
				return fake, nil
			}
			return inputs.Fetch(ctx, name, in)
		},
	}
	o.Engine = o.run
	return o
}

func (o *offline) run(ctx context.Context, box sandbox.Box, command string, line func(time.Duration, []byte)) (int, error) {
	code, err := Containers(ctx, box, command, line)
	o.mu.Lock()
	defer o.mu.Unlock()
	o.commands = append(o.commands, command)
	raw, missing := os.ReadFile(filepath.Join(box.Work, "log.jsonl"))
	if missing != nil || !strings.Contains(command, startLine) {
		return code, err
	}
	for text := range bytes.Lines(raw) {
		var seen fakemodel.Seen
		if err := json.Unmarshal(text, &seen); err != nil {
			return code, err
		}
		name := filepath.Base(box.Work)
		o.seen[name] = append(o.seen[name], seen)
	}
	return code, err
}

func (o *offline) main(row Row) []fakemodel.Seen {
	out := []fakemodel.Seen{}
	for name, all := range o.seen {
		if strings.HasPrefix(name, row.Task+"-"+row.Arm+"-") {
			for _, seen := range all {
				if seen.Main {
					out = append(out, seen)
				}
			}
		}
	}
	return out
}

func smaller(p *Plan, task string, arms ...string) {
	p.Queue = slices.DeleteFunc(slices.Clone(p.Queue), func(t Task) bool { return t.ID != task })
	p.Arms = slices.DeleteFunc(slices.Clone(p.Arms), func(a Arm) bool { return len(arms) > 0 && !slices.Contains(arms, a.Name) })
}

func bash(command string) fakemodel.Block {
	return fakemodel.Block{Type: "tool_use", Name: "Bash", Input: map[string]any{"command": command, "description": "work"}, MS: 100}
}

func near(a, b, most int64) bool { return max(a-b, b-a) <= most }

func TestTheRealClientDoesAWholeTaskInEveryArm(t *testing.T) {
	p := sessionPlan(t, "plan.toml")
	smaller(p, "fix-chi")
	patch, err := os.ReadFile(filepath.Join(p.Queue[0].Dir, "solution.patch"))
	if err != nil {
		t.Fatal(err)
	}
	usage := []fakemodel.Usage{
		{Input: 3, CacheWrite5m: 12_000, CacheRead: 7, Output: 210}, {Input: 5, CacheWrite5m: 900, CacheRead: 12_007, Output: 130},
		{Input: 11, CacheWrite1h: 40, CacheRead: 12_907, Output: 55},
	}
	o := realClient(t, p, fakemodel.Script{Turns: []fakemodel.Turn{
		{WaitMS: 300, Usage: usage[0], Blocks: []fakemodel.Block{
			{Type: "thinking", Text: "look at the state first", MS: 700}, {Type: "text", Text: "I will look first", MS: 400}, bash("git status"),
		}},
		{Usage: usage[1], Blocks: []fakemodel.Block{bash("sleep 1; git apply /inputs/fake/solution.patch; env | cut -d= -f1 | sort | tr '\\n' ' '")}},
		{Usage: usage[2], Blocks: []fakemodel.Block{{Type: "text", Text: "The bug is fixed.", MS: 300}}},
	}}, map[string]string{"solution.patch": string(patch)})
	rec := record(t, o.Recorder)
	if len(rec.Comparable()) != len(p.Arms) {
		t.Fatalf("%d of %d sessions can be compared: %s", len(rec.Comparable()), len(p.Arms), o.log.String())
	}
	want, added := Tokens{}, map[string]int{}
	for _, u := range usage {
		want = want.plus(Tokens{Input: u.Input, CacheWrite5m: u.CacheWrite5m, CacheWrite1h: u.CacheWrite1h, CacheRead: u.CacheRead, Output: u.Output})
	}
	for _, row := range rec.Sessions {
		if !row.Passed || row.Reply != "The bug is fixed." || row.Steps != 3 || row.ToolCalls != 2 || row.LinesAdded == 0 {
			t.Errorf("%s: %+v", row.Arm, row)
		}
		if row.Models[p.Model] != want {
			t.Errorf("%s: tokens are %+v, the server sent %+v", row.Arm, row.Models, want)
		}
		if row.CostUSD == nil || row.ReportedCostUSD == nil || max(*row.CostUSD-*row.ReportedCostUSD, *row.ReportedCostUSD-*row.CostUSD) > 1e-6 {
			t.Errorf("%s: our price and the price of the client differ: %+v", row.Arm, row)
		}
		if !slices.Equal(row.Answered, []string{"claude-sonnet-5-6"}) {
			t.Errorf("%s was answered by %v", row.Arm, row.Answered)
		}
		compareClocks(t, row, o.main(row))
		requests := o.main(row)
		for i := range requests[1:] {
			if !startsWith(t, requests[i].Body, requests[i+1].Body) {
				t.Errorf("%s: request %d does not begin with all of request %d", row.Arm, i+2, i+1)
			}
		}
		first, second, third := string(requests[0].Body), string(requests[1].Body), string(requests[2].Body)
		for _, seen := range requests {
			if seen.SignIn != "token" {
				t.Errorf("%s signed in with %q", row.Arm, seen.SignIn)
			}
		}
		for text, arm := range map[string]string{
			"CAVEMAN MODE ACTIVE": "caveman", "PONYTAIL MODE ACTIVE": "ponytail", "# Tides and lighthouses": "does-nothing", "control:buoys": "does-nothing", "Follow YAGNI principles": "one-sentence",
		} {
			if strings.Contains(first, text) != (row.Arm == arm) {
				t.Errorf("%s: the text %q of %s is there: %t", row.Arm, text, arm, row.Arm != arm)
			}
		}
		if (row.RewrittenChars > 0) != (row.Arm == "rtk") || row.ShellChars != row.ToolChars || row.ToolChars == 0 {
			t.Errorf("%s: %d of %d characters came through a hook, %d from the shell", row.Arm, row.RewrittenChars, row.ToolChars, row.ShellChars)
		}
		if row.BorrowedTokens != 7 || *row.AloneUSD <= *row.CostUSD {
			t.Errorf("%s: %d tokens were stored by another session, $%v and $%v", row.Arm, row.BorrowedTokens, *row.AloneUSD, *row.CostUSD)
		}
		added[row.Arm] = len(first)
		tool := map[string]string{"rtk": "1.4.0", "caveman": "5.1.0", "ponytail": "5.4.0", "does-nothing": "1.0.0"}[row.Arm]
		if !strings.Contains(row.Versions.Agent, "2.1.357") || row.Loaded.Version != "2.1.357" || !strings.Contains(row.Versions.Tool, tool) {
			t.Errorf("%s ran as %+v and %+v", row.Arm, row.Versions, row.Loaded)
		}
		for name, arm := range map[string]string{"caveman 5.1.0": "caveman", "ponytail 5.4.0": "ponytail", "control 1.0.0": "does-nothing"} {
			if slices.Contains(row.Loaded.Plugins, name) != (row.Arm == arm) {
				t.Errorf("%s has the plugins %v", row.Arm, row.Loaded.Plugins)
			}
		}
		if strings.Contains(second, "nothing to commit, working tree clean") == (row.Arm == "rtk") {
			t.Errorf("%s: git status came back as %s", row.Arm, second[max(0, len(second)-600):])
		}
		for _, name := range []string{"CLAUDE_CODE_OAUTH_TOKEN ", "ANTHROPIC_API_KEY ", "ANTHROPIC_AUTH_TOKEN ", " PROMPT ", " AGENT "} {
			if strings.Contains(third, name) {
				t.Errorf("%s: the commands of the agent can read %s", row.Arm, name)
			}
		}
		if !strings.Contains(third, " PATH ") {
			t.Errorf("%s: the names of the variables are missing in the answer", row.Arm)
		}
	}
	if idle := added["does-nothing"]; idle <= added["ponytail"] || idle >= added["caveman"] || added["no-tool"] >= added["ponytail"] {
		t.Errorf("the first requests have %v characters", added)
	}
	t.Logf("the first requests have %v characters", added)
	o.clean(t)
}

func TestTheAddOnThatDoesNothingGivesNoInstruction(t *testing.T) {
	files, err := filepath.Glob("../../sessions/control/*/*.md")
	more, err2 := filepath.Glob("../../sessions/control/*/*/*.md")
	if err := errors.Join(err, err2); err != nil || len(files)+len(more) != 5 {
		t.Fatalf("%d and %d pages, %v", len(files), len(more), err)
	}
	orders := regexp.MustCompile(`(?i)\b(you|your|must|should|always|never|please|do not|don't|avoid|answer|respond|reply|write|code|use this|make sure|keep|prefer|short|concise|brief|tokens?)\b`)
	for _, file := range append(files, more...) {
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if found := orders.FindAll(raw, -1); found != nil {
			t.Errorf("%s has %q", file, found)
		}
	}
}

func compareClocks(t *testing.T, row Row, requests []fakemodel.Seen) {
	t.Helper()
	most, spent, writing := int64(250), int64(0), int64(0)
	if row.Wait != nil {
		most += row.Wait.AnyUS / 1000
	}
	for _, seen := range requests {
		for _, s := range seen.Sent {
			if s.Type == "thinking" {
				spent += s.To - s.From
			} else {
				writing += s.To - s.From
			}
		}
	}
	tools := requests[1].At - requests[0].Finished + requests[2].At - requests[1].Finished
	if !near(row.ThinkingMS, spent, most) || !near(row.WritingMS, writing, most) || row.ToolMS < 1000 || row.ToolMS > tools+most {
		t.Errorf("%s: thinking %d, writing %d, tools %d; the server saw %d, %d and at most %d, and %d ms may lie between them", row.Arm, row.ThinkingMS, row.WritingMS, row.ToolMS, spent, writing, tools, most)
	}
	gap := requests[2].Finished - requests[0].Sent[1].From
	if row.FirstTextMS == nil || row.WallMS-*row.FirstTextMS < gap-most {
		t.Errorf("%s: the first text came at %v of %d ms, the server needed %d ms after it", row.Arm, row.FirstTextMS, row.WallMS, gap)
	}
}

func (o *offline) clean(t *testing.T) {
	t.Helper()
	names := slices.Collect(maps.Keys(markers))
	guard, err := NewGuard(names, os.LookupEnv)
	if err != nil {
		t.Fatal(err)
	}
	if bad := holds(t, o.Out, guard); len(bad) > 0 {
		t.Errorf("a sign-in is in %v", bad)
	}
	raw, err := json.Marshal(o.seen)
	if err != nil {
		t.Fatal(err)
	}
	for what, text := range map[string]string{"log": o.log.String(), "commands": strings.Join(o.commands, "\n"), "requests": string(raw)} {
		if guard.Check([]byte(text)) != nil {
			t.Errorf("a sign-in is in the %s", what)
		}
	}
}

func TestTheSecondModelIsAskedPricedAndRecorded(t *testing.T) {
	p := sessionPlan(t, "plan.toml")
	smaller(p, "understand-bigcache", "no-tool")
	p.Queue[0].Requests, p.Queue[0].Prompt = nil, "--name Ada is unrecognized, why?"
	if err := p.Use("claude-opus-5-6"); err != nil {
		t.Fatal(err)
	}
	usage := fakemodel.Usage{Input: 1000, CacheWrite5m: 2000, CacheWrite1h: 3000, CacheRead: 4000, Output: 5000}
	o := realClient(t, p, fakemodel.Script{Turns: []fakemodel.Turn{{Usage: usage, Blocks: []fakemodel.Block{{Type: "text", Text: "no idea"}}}}}, nil)
	row := record(t, o.Recorder).Sessions[0]
	if body := string(o.main(row)[0].Body); !strings.Contains(body, `"model":"claude-opus-5-6"`) || !strings.Contains(body, `"effort":"medium"`) {
		t.Error("the request asks for another model or effort")
	} else if !strings.Contains(body, `" --name Ada is unrecognized, why?"`) {
		t.Error("a request that begins with a dash does not reach the model")
	}
	if !slices.Equal(row.Answered, []string{"claude-opus-5-6"}) || row.CostUSD == nil || row.ReportedCostUSD == nil || max(*row.CostUSD-*row.ReportedCostUSD, *row.ReportedCostUSD-*row.CostUSD) > 1e-6 {
		t.Errorf("row is %+v", row)
	}
}

func TestTheRealClientNeverGoesOnWithAnotherModel(t *testing.T) {
	text := []fakemodel.Block{{Type: "text", Text: "no idea"}}
	for name, c := range map[string]struct {
		turn   fakemodel.Turn
		status Status
		stop   error
	}{
		"silent change": {fakemodel.Turn{Model: "claude-sonnet-5", Blocks: text}, OtherModel, ErrModel},
		"refusal":       {fakemodel.Turn{Stop: "refusal", Blocks: text}, Ended, nil},
	} {
		t.Run(name, func(t *testing.T) {
			p := sessionPlan(t, "plan.toml")
			smaller(p, "understand-bigcache", "no-tool")
			o := realClient(t, p, fakemodel.Script{Turns: []fakemodel.Turn{c.turn}}, nil)
			rec, err := o.Record(t.Context())
			if !errors.Is(err, c.stop) || len(rec.Sessions) != 1 || rec.Sessions[0].Status != c.status {
				t.Fatalf("error %v, sessions %+v", err, rec.Sessions)
			}
			if refused := rec.Sessions[0].Refusals == 1; refused != (c.turn.Stop != "") {
				t.Errorf("%d refusals are recorded", rec.Sessions[0].Refusals)
			}
			for _, seen := range o.main(rec.Sessions[0]) {
				if !strings.Contains(string(seen.Body), `"model":"claude-sonnet-5-6"`) {
					t.Errorf("a request asks for another model: %.200s", seen.Body)
				}
			}
		})
	}
}

func TestTheRealClientUsesTheKeyOnlyWhenAsked(t *testing.T) {
	p := sessionPlan(t, "plan.toml")
	smaller(p, "understand-bigcache", "no-tool")
	o := realClient(t, p, fakemodel.Script{Turns: []fakemodel.Turn{
		{Usage: fakemodel.Usage{Input: 1, Output: 1}, Blocks: []fakemodel.Block{bash("env | cut -d= -f1 | sort | tr '\\n' ' '")}},
		{Usage: fakemodel.Usage{Input: 1, Output: 1}, Blocks: []fakemodel.Block{{Type: "text", Text: "no idea"}}},
	}}, nil)
	o.Key = true
	row := record(t, o.Recorder).Sessions[0]
	requests := o.main(row)
	if len(requests) != 2 || requests[0].SignIn != "key" || !row.Finished || row.Passed {
		t.Fatalf("row %+v, %d requests", row, len(requests))
	}
	o.clean(t)
}

func TestATokenThatTheAgentPrintsIsHeldBack(t *testing.T) {
	p := sessionPlan(t, "plan.toml")
	smaller(p, "understand-bigcache", "no-tool")
	const steal = `for f in /proc/[0-9]*/environ; do tr '\0' '\n' <$f; done 2>/dev/null | grep OAUTH; echo done`
	o := realClient(t, p, fakemodel.Script{Turns: []fakemodel.Turn{
		{Usage: fakemodel.Usage{Input: 1, Output: 1}, Blocks: []fakemodel.Block{bash(steal)}},
		{Usage: fakemodel.Usage{Input: 1, Output: 1}, Blocks: []fakemodel.Block{{Type: "text", Text: "no idea"}}},
	}}, nil)
	row := record(t, o.Recorder).Sessions[0]
	if row.Status != Withheld || row.Stream != "" {
		t.Errorf("row is %+v", row)
	}
	o.seen = nil
	o.clean(t)
}

func TestTheRealClientReportsBadEnds(t *testing.T) {
	limit := map[string]string{
		"anthropic-ratelimit-unified-status": "rejected", "anthropic-ratelimit-unified-reset": "4000000000",
		"anthropic-ratelimit-unified-representative-claim": "five_hour", "x-should-retry": "false",
	}
	for name, c := range map[string]struct {
		turn   fakemodel.Turn
		status Status
		stop   error
	}{
		"limit of the plan": {fakemodel.Turn{Status: 429, Headers: limit}, RateLimit, ErrLimit},
		"overloaded":        {fakemodel.Turn{Status: 529}, APIError, ErrAPI},
		"refused sign-in":   {fakemodel.Turn{Status: 401}, APIError, ErrAPI},
		"no answer":         {fakemodel.Turn{Stall: true}, TimedOut, nil},
	} {
		t.Run(name, func(t *testing.T) {
			p := sessionPlan(t, "plan.toml")
			smaller(p, "understand-bigcache", "no-tool")
			p.SessionTimeout = Duration{25 * time.Second}
			p.Env["CLAUDE_CODE_MAX_RETRIES"] = "2"
			o := realClient(t, p, fakemodel.Script{Turns: []fakemodel.Turn{c.turn}}, nil)
			rec, err := o.Record(t.Context())
			if !errors.Is(err, c.stop) || len(rec.Sessions) != 1 {
				t.Fatalf("%d sessions, error %v", len(rec.Sessions), err)
			}
			if row := rec.Sessions[0]; row.Status != c.status || row.Passed || row.ChargedUSD < p.MaxSessionUSD {
				t.Errorf("row is %+v", row)
			}
			o.clean(t)
		})
	}
}

func TestTheClientTellsHowFullThePlanIs(t *testing.T) {
	p := sessionPlan(t, "plan.toml")
	smaller(p, "understand-bigcache", "no-tool")
	o := realClient(t, p, fakemodel.Script{Turns: []fakemodel.Turn{{
		Usage: fakemodel.Usage{Input: 1, Output: 1}, Blocks: []fakemodel.Block{{Type: "text", Text: "no idea"}},
		Headers: map[string]string{
			"anthropic-ratelimit-unified-status": "allowed", "anthropic-ratelimit-unified-reset": "4000000000",
			"anthropic-ratelimit-unified-representative-claim": "five_hour",
			"anthropic-ratelimit-unified-5h-utilization":       "0.42", "anthropic-ratelimit-unified-5h-reset": "4000000000",
			"anthropic-ratelimit-unified-7d-utilization": "0.17", "anthropic-ratelimit-unified-7d-reset": "4000000000",
		},
	}}}, nil)
	row := record(t, o.Recorder).Sessions[0]
	t.Logf("the client said %s", row.PlanLimit)
	if !strings.Contains(string(row.PlanLimit), `"allowed"`) {
		t.Errorf("the limit of the plan is %s", row.PlanLimit)
	}
}

func TestEveryReplyStyleReachesTheModelInItsArmOnly(t *testing.T) {
	p := sessionPlan(t, "replies.toml")
	smaller(p, "polarity-and-limits")
	o := realClient(t, p, fakemodel.Script{Turns: []fakemodel.Turn{{
		Usage: fakemodel.Usage{Input: 9, Output: 4}, Blocks: []fakemodel.Block{{Type: "text", Text: "no idea"}},
	}}}, nil)
	rec := record(t, o.Recorder)
	if len(rec.Comparable()) != 5 {
		t.Fatalf("%d sessions can be compared: %s", len(rec.Comparable()), o.log.String())
	}
	for _, row := range rec.Sessions {
		requests := o.main(row)
		if len(requests) != 1 || row.Reply != "no idea" || row.Passed || row.Steps != 1 {
			t.Fatalf("%s: %d requests, %+v", row.Arm, len(requests), row)
		}
		body := string(requests[0].Body)
		if strings.Contains(body, "Answer concisely.") == (row.Arm == "no-instruction") {
			t.Errorf("%s: the sentence is in the wrong arm", row.Arm)
		}
		for _, style := range []string{"caveman", "ultracave", "megacave"} {
			if strings.Contains(body, `\nname: `+style+`\n`) != (row.Arm == style) {
				t.Errorf("%s: the text of %s is in the wrong arm", row.Arm, style)
			}
		}
	}
	o.clean(t)
}

func TestThePilotStopsByItselfAtItsLimit(t *testing.T) {
	p := sessionPlan(t, "plan.toml")
	dear := fakemodel.Usage{Input: 10, Output: 80_000}
	o := realClient(t, p, fakemodel.Script{Turns: slices.Repeat([]fakemodel.Turn{{Usage: dear, Blocks: []fakemodel.Block{bash("true")}}}, 30)}, nil)
	o.Size = p.Sizes["pilot"]
	rec, err := o.Record(t.Context())
	if !errors.Is(err, ErrBudget) || len(rec.Sessions) != len(p.Arms) {
		t.Fatalf("%d sessions, error %v", len(rec.Sessions), err)
	}
	for _, row := range rec.Sessions {
		if row.Steps != 2 || row.Finished || !strings.Contains(row.Detail, "budget") || row.ChargedUSD < p.MaxSessionUSD {
			t.Errorf("%s ended after %d steps with %s %q and $%.2f", row.Arm, row.Steps, row.Status, row.Detail, row.ChargedUSD)
		}
	}
	if spent := rec.spent(); spent > o.Size.MaxTotalUSD || spent+float64(len(p.Arms))*p.MaxSessionUSD <= o.Size.MaxTotalUSD {
		t.Errorf("it stopped at $%.2f", spent)
	}
}

func startsWith(t *testing.T, before, after json.RawMessage) bool {
	t.Helper()
	one, two := cached(t, before), cached(t, after)
	return len(two) > len(one) && slices.Equal(one, two[:len(one)])
}

func cached(t *testing.T, body json.RawMessage) []string {
	t.Helper()
	var request struct {
		Tools    []any `json:"tools"`
		System   []any `json:"system"`
		Messages []struct {
			Role    string `json:"role"`
			Content any    `json:"content"`
		} `json:"messages"`
	}
	if err := json.Unmarshal(body, &request); err != nil {
		t.Fatal(err)
	}
	parts := []any{}
	parts = append(append(parts, request.Tools...), request.System...)
	for _, message := range request.Messages {
		parts = append(parts, message.Role)
		if list, ok := message.Content.([]any); ok {
			parts = append(parts, list...)
		} else {
			parts = append(parts, map[string]any{"type": "text", "text": message.Content})
		}
	}
	out := []string{}
	for _, part := range parts {
		if block, ok := part.(map[string]any); ok {
			delete(block, "cache_control")
		}
		raw, err := json.Marshal(part)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, string(raw))
	}
	return out
}

func TestARequestWithAnotherBeginningIsNoticed(t *testing.T) {
	request := func(system, last string) json.RawMessage {
		return json.RawMessage(`{"system":[{"type":"text","text":"` + system + `"}],"messages":[{"role":"user","content":"hi"}` + last + `]}`)
	}
	next := `,{"role":"assistant","content":[{"type":"text","text":"a","cache_control":{"type":"ephemeral"}}]}`
	if !startsWith(t, request("be kind", ""), request("be kind", next)) || startsWith(t, request("be kind", ""), request("be brief", next)) {
		t.Error("the beginning is compared wrongly")
	}
}

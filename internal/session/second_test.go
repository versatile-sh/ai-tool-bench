package session

import (
	"encoding/json"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/fakemodel"
	"github.com/versatile-sh/ai-tool-bench/internal/sandbox"
)

const talking = `claude -p --input-format stream-json --model "$MODEL" --effort medium --max-budget-usd "$MAX_USD" ` +
	`--output-format stream-json --verbose --include-partial-messages --permission-mode bypassPermissions ` +
	`--strict-mcp-config --disallowedTools "WebFetch,WebSearch,AskUserQuestion"`

func ownTask(t *testing.T, p *Plan, files map[string]string) *Task {
	t.Helper()
	dir := t.TempDir()
	for name, text := range files {
		path := filepath.Join(dir, name)
		if err := errors.Join(os.MkdirAll(filepath.Dir(path), 0o755), os.WriteFile(path, []byte(text), 0o600)); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(filepath.Join(dir, "check"), 0o755); err != nil {
		t.Fatal(err)
	}
	p.CheckCommand = "sh /inputs/check/check.sh"
	p.Queue = []Task{{
		ID: filepath.Base(dir), Group: "own", Repo: "picocolors", Prompt: "do it", Dir: dir, Checks: Checks{Works: []string{"job"}},
	}}
	return &p.Queue[0]
}

func talk1(text string) fakemodel.Turn {
	return fakemodel.Turn{Usage: fakemodel.Usage{Input: 10, Output: 2}, Blocks: []fakemodel.Block{{Type: "text", Text: text}}}
}

func fileOf(t *testing.T, o *offline, name string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(o.Out, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func TestTheRealClientTalksWithThePerson(t *testing.T) {
	p := lookPlan(t, "no-tool", "caveman")
	p.Talk = talking
	task := ownTask(t, p, map[string]string{"check/check.sh": "grep -q 'final plan' /work/reply.txt && echo PASS job\n"})
	person := customer()
	person.MaxTurns = 9
	task.Person = &person
	o := realClient(t, p, fakemodel.Script{Turns: []fakemodel.Turn{
		{Usage: fakemodel.Usage{Input: 10, Output: 2}, Blocks: []fakemodel.Block{{Type: "text", Text: "Q1 - Deadline: when must it be ready?"}, bash("env; cat /proc/*/cmdline | tr '\\0' ' '")}},
		talk1("I wait for the answer."), talk1("1. Which currency?\n2. Which colour?"), talk1("Does this plan look good?"), talk1("I start now."), talk1("The final plan."), talk1("never asked for"),
	}}, nil)
	p.Talk = "fakemodel /inputs/fake/script.json /work/log.jsonl " + p.Talk
	for _, row := range record(t, o.Recorder).Sessions {
		if !row.Passed || row.Status != Ended || row.Reply != "The final plan." || row.Steps != 6 || row.Tokens.Input != 60 || row.Tokens.Output != 12 {
			t.Fatalf("%s: %s %s %q, %d steps, %+v", row.Arm, row.Status, row.Detail, row.Reply, row.Steps, row.Tokens)
		}
		if row.CostUSD == nil || row.ReportedCostUSD == nil || max(*row.CostUSD-*row.ReportedCostUSD, *row.ReportedCostUSD-*row.CostUSD) > 1e-9 {
			t.Errorf("%s: our price and the price of the client differ", row.Arm)
		}
		d := row.Dialogue
		if d == nil || d.Turns != 5 || d.Questions != 4 || d.Neutral != 1 || d.Limited || !slices.Equal(d.Facts, []string{"deadline", "currency"}) {
			t.Fatalf("%s: the dialogue is %+v", row.Arm, d)
		}
		var turns []Exchanged
		if err := json.Unmarshal([]byte(fileOf(t, o, d.File)), &turns); err != nil {
			t.Fatal(err)
		}
		requests := o.main(row)
		for i, at := range []int{2, 3, 4, 5} {
			said, err := json.Marshal(turns[i].Person)
			if err != nil {
				t.Fatal(err)
			}
			if text := string(said[1 : len(said)-1]); !strings.Contains(string(requests[at].Body), text) || strings.Contains(string(requests[at-1].Body), text) {
				t.Errorf("%s: the answer %q did not arrive in its turn", row.Arm, text)
			}
		}
		for _, seen := range requests {
			body := string(seen.Body)
			if strings.Contains(body, "Two clerks") {
				t.Errorf("%s: a fact came out without a question", row.Arm)
			}
			if strings.Contains(body, `"name":"AskUserQuestion"`) {
				t.Errorf("%s: the agent has a tool that nobody answers", row.Arm)
			}
			if n := strings.Count(body, "CAVEMAN MODE ACTIVE — mode:"); n != strings.Count(string(requests[0].Body), "CAVEMAN MODE ACTIVE — mode:") || (n > 0) != (row.Arm == "caveman") {
				t.Errorf("%s: the tool started more than once", row.Arm)
			}
		}
	}
	o.clean(t)
}

func TestThePersonEndsATalkThatNeverEnds(t *testing.T) {
	p := lookPlan(t, "no-tool")
	p.Talk = talking
	person := customer()
	person.MaxTurns = 2
	ownTask(t, p, map[string]string{"check/check.sh": "echo PASS job\n"}).Person = &person
	turns := slices.Repeat([]fakemodel.Turn{talk1("Which colour?")}, 8)
	o := realClient(t, p, fakemodel.Script{Turns: turns}, nil)
	p.Talk = "fakemodel /inputs/fake/script.json /work/log.jsonl " + p.Talk
	row := record(t, o.Recorder).Sessions[0]
	if row.Dialogue == nil || !row.Dialogue.Limited || row.Dialogue.Turns != 3 || row.Steps != 3 {
		t.Fatalf("%s after %d steps: %+v", row.Status, row.Steps, row.Dialogue)
	}
	if last := o.main(row)[2]; !strings.Contains(string(last.Body), "I have no wish there.\\n\\nWrite the plan.") {
		t.Error("the last message of the person has no answer or no request for the plan")
	}
}

const leaveOrFind = `
if [ -f /work/repo/work.txt ] || [ -f /work/tmp/a.md ]; then
  echo SEC""OND; cat /work/tmp/a.md /work/reply.txt; git status --short; git log --oneline; ls -A /work /work/tmp /work/repo ~; cat picocolors.js | head -n 1
  echo more >>/work/repo/second.txt
else
  mkdir -p /work/tmp; echo handed-""text >/work/tmp/a.md; echo hid""den >/work/tmp/other"".txt; echo one >/work/repo/work.txt; echo MARK-""FIRST >~/left""over
  ln -s /etc/hostname /work/tmp/link.md; ln -s / /work/root
fi`

func TestASecondSessionGetsOnlyWhatItsPlanNames(t *testing.T) {
	p := lookPlan(t, "no-tool", "caveman")
	task := ownTask(t, p, map[string]string{
		"check/check.sh": "echo PASS job; echo COUNT part $PART 9; ls -A /work/repo\n",
		"a.patch":        "diff --git a/fault.txt b/fault.txt\nnew file mode 100644\n--- /dev/null\n+++ b/fault.txt\n@@ -0,0 +1 @@\n+a planted fault\n",
	})
	checks := Checks{Works: []string{"job"}}
	task.Second = []Second{
		{Keep: []string{"repo", "tmp/a.md"}, Side: "none", Prompt: "go on", Checks: checks},
		{Keep: []string{"tmp/a.md", "reply.txt", "nothing/*.md", "root/etc/host*"}, Side: "same", Prompt: "go on", Checks: checks},
		{Keep: []string{"repo"}, Side: "none", Patch: "a.patch", Prompt: "go on", Checks: checks},
	}
	usage := fakemodel.Usage{Input: 1000, CacheRead: 5, Output: 10}
	o := realClient(t, p, fakemodel.Script{Turns: []fakemodel.Turn{
		{Usage: usage, Blocks: []fakemodel.Block{bash(leaveOrFind)}}, {Usage: usage, Blocks: []fakemodel.Block{{Type: "text", Text: "the last word"}}},
	}}, nil)
	for _, row := range record(t, o.Recorder).Sessions {
		if len(row.Second) != 3 || !row.SameTime || row.Counts[0] != (Count{"part", 0, 9}) || row.LinesAdded != 1 {
			t.Fatalf("%s: %+v", row.Arm, row)
		}
		found := []string{}
		for i, next := range row.Second {
			if !next.Passed || !next.SameTime || next.Part != i+1 || next.Counts[0] != (Count{"part", i + 1, 9}) || next.LinesAdded != 1 || next.Steps != 2 || next.LinesRemoved != 0 {
				t.Errorf("%s, session %d: %+v", row.Arm, i+1, next)
			}
			text := unzipped(t, filepath.Join(o.Out, next.Stream))
			if !strings.Contains(text, "SECOND") || strings.Contains(text, "MARK-FIRST") || strings.Contains(text, "hidden") || strings.Contains(text, "other.txt") || strings.Contains(text, "leftover") {
				t.Errorf("%s, session %d started with the wrong files", row.Arm, i+1)
			}
			if side := map[bool]string{true: row.Arm, false: "no-tool"}[i == 1]; next.Side != side || strings.Contains(text, "CAVEMAN MODE ACTIVE") != (side == "caveman") {
				t.Errorf("%s, session %d ran as %s", row.Arm, i+1, next.Side)
			}
			found = append(found, text)
		}
		for i, want := range [][]string{
			{"handed-text", "?? work.txt", "Start"}, {"handed-text", "the last word", "Start"}, {`fault.txt\n`, `work.txt\n`, "Start"},
		} {
			for _, text := range want {
				if !strings.Contains(found[i], text) {
					t.Errorf("%s, session %d misses %q", row.Arm, i+1, text)
				}
			}
		}
		if strings.Contains(found[2], "?? fault.txt") || strings.Contains(found[1], "module.exports") || strings.Contains(found[1], "?? work.txt") {
			t.Errorf("%s: the planted change can be seen, or the repository was handed over", row.Arm)
		}
		if row.Second[0].Missing != nil || !slices.Equal(row.Second[1].Missing, []string{"nothing/*.md", "root/etc/host*"}) {
			t.Errorf("%s: missing are %v and %v", row.Arm, row.Second[0].Missing, row.Second[1].Missing)
		}
		if s := row.Sum; s == nil || s.Sessions != 4 || !s.Passed || s.Tokens.Input != 8000 || s.Steps != 8 || s.ToolCalls != 4 || s.WallMS <= row.WallMS || near(int64(*s.CostUSD*1e9), int64(*row.CostUSD*4e9), 10) == false {
			t.Errorf("%s: the sum is %+v", row.Arm, row.Sum)
		}
	}
	o.clean(t)
}

func TestALimitInASecondSessionBreaksTheBlock(t *testing.T) {
	s := newStage()
	calls := 0
	s.say = func(_ string, box sandbox.Box) ([]string, int) {
		s.mu.Lock()
		defer s.mu.Unlock()
		if strings.Contains(box.Env["PROMPT"], "again") {
			calls++
			if calls == 1 {
				return []string{`{"event":"end","final":{"ok":false,"api_status":429}}`}, 1
			}
		}
		return []string{goodEnd}, 0
	}
	s.files["check"] = "PASS job\nPASS empty\nPASS escape\n"
	r := recorder(t, s, 1, 100)
	r.Plan.Queue[0].Second = []Second{{Keep: []string{"reply.txt"}, Side: "none", Prompt: "again", Checks: Checks{Works: []string{"job"}}}}
	rec, err := r.Record(t.Context())
	if !errors.Is(err, ErrLimit) || len(rec.Comparable()) != 0 || len(rec.Measures()) != 0 {
		t.Fatalf("%v, %d rows can be compared", err, len(rec.Comparable()))
	}
	if rec = record(t, r); len(rec.Comparable()) != 3 {
		t.Fatalf("%d rows can be compared after the second try", len(rec.Comparable()))
	}
	for _, m := range rec.Measures() {
		if !*m.Passed || m.CostUSD == nil || *m.CostUSD != 2 {
			t.Errorf("the published row is %+v", m)
		}
	}
	if want := 5 * 2 * 1.0; rec.spent() < want {
		t.Errorf("only $%v are counted", rec.spent())
	}
}

func TestTheBudgetCountsTheSecondSessions(t *testing.T) {
	r := recorder(t, newStage(), 1, 14.9)
	r.Plan.Queue[0].Second = []Second{{Keep: []string{"reply.txt"}, Side: "none", Prompt: "again", Checks: Checks{Works: []string{"job"}}}}
	if _, err := r.Record(t.Context()); !errors.Is(err, ErrBudget) {
		t.Errorf("three pairs at $2.50 each started below $15: %v", err)
	}
	r.Plan.Sizes, r.Plan.Estimate.GroupTime.Duration = map[string]Size{"one": {Runs: 1, MaxTotalUSD: 20}}, 60
	if offer := r.Plan.Offers()[0]; offer.Sessions != 6 || offer.PerArm != 1 || offer.Time != 120 {
		t.Errorf("the offer is %+v", offer)
	}
}

func TestTheJobStartsAfterThePlantedChange(t *testing.T) {
	const changed = "diff --git a/package.json b/package.json\n--- a/package.json\n+++ b/package.json\n@@ -1,3 +1,4 @@\n {\n+  \"planted\": \"an existing file\",\n   \"name\": \"picocolors\",\n   \"version\": \"1.1.0\",\n"
	p := lookPlan(t, "no-tool")
	ownTask(t, p, map[string]string{
		"check/check.sh": "echo PASS job\necho COUNT found 4 6\necho COUNT right 4 7\necho COUNT wrong 8 7\n",
		startPatch:       "diff --git a/planted.txt b/planted.txt\nnew file mode 100644\n--- /dev/null\n+++ b/planted.txt\n@@ -0,0 +1 @@\n+planted\n" + changed,
	})
	usage := fakemodel.Usage{Input: 1, Output: 1}
	o := realClient(t, p, fakemodel.Script{Turns: []fakemodel.Turn{
		{Usage: usage, Blocks: []fakemodel.Block{bash("git log --format=%s; git diff HEAD~1; git status --short; ls /inputs /work; echo mine >mine.txt")}},
		{Usage: usage, Blocks: []fakemodel.Block{{Type: "text", Text: "done"}}},
	}}, nil)
	row := record(t, o.Recorder).Sessions[0]
	text := unzipped(t, filepath.Join(o.Out, row.Stream))
	if !strings.Contains(text, `change\nStart\n`) || !strings.Contains(text, "+planted") || !strings.Contains(text, "an existing file") || strings.Contains(text, startPatch) || strings.Contains(text, "?? planted") {
		t.Error("the agent does not find the change as the last commit, or it finds the patch")
	}
	if diff := fileOf(t, o, row.Diff); row.LinesAdded != 1 || strings.Contains(diff, "planted") || !strings.Contains(diff, "+mine") {
		t.Errorf("the work of the agent is %d lines:\n%s", row.LinesAdded, diff)
	}
	if !slices.Equal(row.Counts, []Count{{"found", 4, 6}, {"right", 4, 7}}) {
		t.Errorf("the counts are %v", row.Counts)
	}
}

func TestARowSaysWhetherTheSkillWasLoaded(t *testing.T) {
	const page = "mkdir -p ~/.claude/skills/marked && printf -- '---\\nname: marked\\ndescription: a page\\n---\\nMARK-BODY\\n' >~/.claude/skills/marked/SKILL.md"
	p := lookPlan(t, "no-tool")
	p.Arms = append(p.Arms, Arm{Name: "named", Install: page, PromptPrefix: "/marked ", Skill: "marked"}, Arm{Name: "called", Install: page, Skill: "marked"},
		Arm{Name: "ignored", Install: page, Skill: "other"}, Arm{Name: "missing", PromptPrefix: "/marked ", Skill: "marked"})
	usage := fakemodel.Usage{Input: 1, Output: 1}
	o := realClient(t, p, fakemodel.Script{Turns: []fakemodel.Turn{
		{Usage: usage, Blocks: []fakemodel.Block{{Type: "tool_use", Name: "Skill", Input: map[string]any{"skill": "marked"}}}},
		{Usage: usage, Blocks: []fakemodel.Block{{Type: "text", Text: "done"}}},
	}}, nil)
	got, loaded := map[string]string{}, []string{}
	for _, row := range record(t, o.Recorder).Sessions {
		if len(row.SkillsLoaded) > 0 {
			loaded = append(loaded, row.Arm+": "+strings.Join(row.SkillsLoaded, " "))
		}
		if kept := strings.Contains(unzipped(t, filepath.Join(o.Out, row.Stream)), `{"aibench":"loaded","skill":"marked"}`); kept != (len(row.SkillsLoaded) > 0) {
			t.Errorf("%s: the kept stream says %t", row.Arm, kept)
		}
		started := "unknown"
		if row.Started != nil {
			started = map[bool]string{true: "started", false: "not started"}[*row.Started]
		}
		if strings.Contains(string(o.main(row)[0].Body), "MARK-BODY") {
			started += " at once"
		}
		if !slices.Equal(row.Skills, []string{"marked"}) {
			t.Errorf("%s called %v", row.Arm, row.Skills)
		}
		got[row.Arm] = started
	}
	if want := map[string]string{"no-tool": "unknown", "named": "started at once", "called": "started", "ignored": "not started", "missing": "not started"}; !maps.Equal(got, want) {
		t.Errorf("the skill was used like this: %v", got)
	}
	if slices.Sort(loaded); !slices.Equal(loaded, []string{"called: marked", "ignored: marked", "named: marked"}) {
		t.Errorf("the client loaded %v", loaded)
	}
}

func TestTheRealClientContinuesASavedTalk(t *testing.T) {
	p := lookPlan(t, "no-tool")
	first := realClient(t, p, fakemodel.Script{Turns: []fakemodel.Turn{
		{Usage: fakemodel.Usage{Input: 1, Output: 1}, Blocks: []fakemodel.Block{bash("echo an-early-result")}}, talk1("the early answer"),
		{Usage: fakemodel.Usage{Input: 1, Output: 1}, Blocks: []fakemodel.Block{bash("cat ~/.claude/projects/*/*.jsonl")}}, talk1("the late answer"),
	}}, nil)
	p.Agent = strings.TrimSpace(p.Agent) + " && cp ~/.claude/projects/*/*.jsonl /work/repo/saved.jsonl"
	row := record(t, first.Recorder).Sessions[0]
	saved := []string{}
	for line := range strings.Lines(fileOf(t, first, row.Diff)) {
		if text, ok := strings.CutPrefix(line, "+{"); ok {
			saved = append(saved, "{"+text)
		}
	}
	if len(saved) < 4 {
		t.Fatalf("%s %s, %d lines were saved", row.Status, row.Detail, len(saved))
	}
	p = lookPlan(t, "no-tool")
	next := realClient(t, p, fakemodel.Script{Turns: slices.Repeat([]fakemodel.Turn{talk1("the late answer")}, 9)}, map[string]string{"saved.jsonl": strings.Join(saved, "")})
	p.Arms[0].Flags = "--resume /inputs/fake/saved.jsonl"
	row = record(t, next.Recorder).Sessions[0]
	if row.Status != Ended || row.Reply != "the late answer" || row.Steps != 1 {
		t.Fatalf("%s %s, %d steps, %q", row.Status, row.Detail, row.Steps, row.Reply)
	}
	body := string(next.main(row)[0].Body)
	for _, text := range []string{"an-early-result", "the early answer"} {
		if !strings.Contains(body, text) {
			t.Errorf("the saved talk misses %q", text)
		}
	}
}

func TestACheckThatDoesNotFinishIsNoVerdict(t *testing.T) {
	p := lookPlan(t, "no-tool")
	task := ownTask(t, p, map[string]string{"check/check.sh": "echo PASS job; echo COUNT found 0 6; [ ! -f /work/repo/once.txt ] || [ -f /tmp/tried ] || { touch /tmp/tried; rm -rf /work/repo/package.json; sleep 30; }; [ -f /work/repo/package.json ] || exit 1; git -C /work/repo show -s --format=%s \"$1\"; sleep $(cat /work/repo/wait.txt 2>/dev/null || echo 0)\n"})
	p.CheckCommand += ` "$BASE"`
	p.CheckSeconds = 4
	dir := t.TempDir()
	if err := copyTree(seedOf(t, p, task.Repo, fetched(t, p, task.Repo)), dir); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"quick", "once", "wait"} {
		slow := name == "wait"
		if name != "quick" {
			if err := os.WriteFile(filepath.Join(dir, "repo", name+".txt"), []byte("30"), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		done, err := p.Check(t.Context(), Containers, tools(t, p), *task, dir)
		if err != nil {
			t.Fatal(err)
		}
		if (done.Broken != "") != slow || done.Correct() == slow || (done.Counts == nil) != slow || !strings.Contains(string(done.Output), "\nStart\n") {
			t.Errorf("%s: %+v\n%s", name, done, done.Output)
		}
	}
}

func TestLinksOfTheAgentNeverLeadToTheMachine(t *testing.T) {
	outside, work := t.TempDir(), t.TempDir()
	secretFile := filepath.Join(outside, "file")
	if err := errors.Join(os.WriteFile(secretFile, []byte("private"), 0o600), os.Symlink(secretFile, filepath.Join(work, "reply.txt")), os.Symlink(outside, filepath.Join(work, "out"))); err != nil {
		t.Fatal(err)
	}
	if raw, err := readBelow(work, "out/file"); err == nil {
		t.Errorf("a link gave %q", raw)
	}
	if raw, err := readBelow(work, "reply.txt"); err == nil {
		t.Errorf("a link gave %q", raw)
	}
	if err := writeBelow(work, "reply.txt", []byte("reply")); err != nil {
		t.Error(err)
	}
	raw, err := os.ReadFile(secretFile)
	if err != nil || string(raw) != "private" {
		t.Errorf("a file of the machine is now %q, %v", raw, err)
	}
	if found, err := keep(work, t.TempDir(), "out/*"); found {
		t.Errorf("a file outside was handed over, %v", err)
	}
}

func TestAVagueSecondSessionIsRefused(t *testing.T) {
	good := Second{Keep: []string{"repo"}, Side: "none", Prompt: "x", Checks: Checks{Works: []string{"job"}}}
	p := plan(t)
	if err := p.validateMore(Task{Second: []Second{good}}); err != nil {
		t.Fatal(err)
	}
	for name, spoil := range map[string]func(*Second){
		"no files": func(s *Second) { s.Keep = nil }, "a path outside": func(s *Second) { s.Keep = []string{"../x"} }, "a bad pattern": func(s *Second) { s.Keep = []string{"[a"} },
		"no side": func(s *Second) { s.Side = "" }, "no prompt": func(s *Second) { s.Prompt = "" }, "no checks": func(s *Second) { s.Checks = Checks{} },
		"a missing patch": func(s *Second) { s.Patch = "none.patch" },
	} {
		s := good
		spoil(&s)
		if p.validateMore(Task{Second: []Second{s}}) == nil {
			t.Errorf("%s is accepted", name)
		}
	}
	person := customer()
	if p.validateMore(Task{Person: &person}) == nil {
		t.Error("a person without a way to talk is accepted")
	}
}

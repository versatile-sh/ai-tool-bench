package session

import (
	"cmp"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/fakemodel"
)

func firstWords(t *testing.T, seen fakemodel.Seen) string {
	t.Helper()
	var body struct {
		Messages []struct {
			Role    string
			Content json.RawMessage
		}
	}
	if err := json.Unmarshal(seen.Body, &body); err != nil || len(body.Messages) == 0 {
		t.Fatalf("no message: %v", err)
	}
	var blocks []struct{ Text string }
	if err := json.Unmarshal(body.Messages[0].Content, &blocks); err != nil {
		t.Fatal(err)
	}
	out := []string{}
	for _, b := range blocks {
		if !strings.HasPrefix(b.Text, "<system-reminder>") {
			out = append(out, b.Text)
		}
	}
	return strings.Join(out, "\n")
}

func TestTheRealClientGivesEachSideOfASkillWhatItsPlanSays(t *testing.T) {
	for name, p := range everySkill(t) {
		t.Run(name, func(t *testing.T) { seeSides(t, p) })
	}
}

func seeSides(t *testing.T, p *Plan) {
	t.Helper()
	longest := slices.MaxFunc(p.Queue, func(a, b Task) int { return cmp.Compare(len(a.Requests[0].Text), len(b.Requests[0].Text)) })
	smaller(p, longest.ID)
	request := strings.TrimSpace(longest.Requests[0].Text)
	o := realClient(t, p, fakemodel.Script{Turns: []fakemodel.Turn{talk1("done")}}, nil)
	roles := map[string]int{}
	for _, row := range record(t, o.Recorder).Sessions {
		arm := p.Arms[slices.IndexFunc(p.Arms, func(a Arm) bool { return a.Name == row.Arm })]
		roles[arm.Role]++
		if row.Status != Ended || row.Reply != "done" {
			t.Fatalf("%s: %s %s", row.Arm, row.Status, row.Detail)
		}
		text := firstWords(t, o.main(row)[0])
		t.Logf("%s: %d characters", row.Arm, len(text))
		if !strings.Contains(text, request+arm.PromptSuffix) {
			t.Errorf("%s was not asked %q:\n%s", row.Arm, request+arm.PromptSuffix, text)
		}
		if arm.Skill == "" {
			if text != request+arm.PromptSuffix || row.Started != nil {
				t.Errorf("%s got more than the request:\n%s", row.Arm, text)
			}
			continue
		}
		if row.Started == nil || !*row.Started || !slices.Contains(row.Loaded.Skills, arm.Skill) || !strings.Contains(text, beforeEachSkill+homeDir+"/.claude/skills/"+arm.Skill+"\n") {
			t.Errorf("%s did not load %s, only %v", row.Arm, arm.Skill, row.SkillsLoaded)
		}
	}
	if want := (map[string]int{"baseline": 1, "control": 1, "tool": 1}); roles["baseline"] != 1 || len(roles) != len(want) {
		t.Errorf("the sides are %v, want %v", roles, want)
	}
}

package session

import (
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/fakemodel"
)

func TestABrokenBeginningCanBeProvoked(t *testing.T) {
	p := sessionPlan(t, "plan.toml")
	smaller(p, "fix-chi", "no-tool")
	plain := p.Arms[0]
	p.Arms = nil
	const call = "claude -p --model claude-sonnet-5-6 --output-format stream-json --verbose --include-partial-messages --permission-mode bypassPermissions --strict-mcp-config "
	const rewrite = "sed -i 's/a long result/a short one/g' ~/.claude/projects/*/*.jsonl"
	broken := map[string]bool{"goes-on": false, "other-instructions": false, "other-tools": true, "older-result-changed": true}
	for name, steps := range map[string][2]string{
		"goes-on": {"true", ""}, "other-instructions": {"true", "--append-system-prompt 'Be brief.'"}, "other-tools": {"true", "--disallowedTools Write --"}, "older-result-changed": {rewrite, ""},
	} {
		arm := plain
		arm.Name, arm.Env = name, map[string]string{"STEPS": call + "'look around'; " + steps[0] + "; " + call + "--continue " + steps[1] + " 'go on'"}
		p.Arms = append(p.Arms, arm)
	}
	p.Agent = `sh -c "$STEPS"`
	o := realClient(t, p, fakemodel.Script{Turns: []fakemodel.Turn{
		{Usage: fakemodel.Usage{Input: 2, Output: 5}, Blocks: []fakemodel.Block{bash("echo a long result")}},
		{Usage: fakemodel.Usage{Input: 2, Output: 5}, Blocks: []fakemodel.Block{{Type: "text", Text: "seen"}}},
		{Usage: fakemodel.Usage{Input: 2, Output: 5}, Blocks: []fakemodel.Block{{Type: "text", Text: "done"}}},
	}}, nil)
	rec, err := o.Record(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range rec.Sessions {
		requests := o.main(row)
		if len(requests) != 3 {
			t.Fatalf("%s: %d requests, %s %s", row.Arm, len(requests), row.Status, row.Detail)
		}
		if !strings.Contains(string(requests[1].Body), "a long result") || !startsWith(t, requests[0].Body, requests[1].Body) {
			t.Errorf("%s: the first two requests do not follow from each other", row.Arm)
		}
		if startsWith(t, requests[1].Body, requests[2].Body) == broken[row.Arm] {
			t.Errorf("%s: the beginning is broken: %t", row.Arm, !broken[row.Arm])
		}
	}
}

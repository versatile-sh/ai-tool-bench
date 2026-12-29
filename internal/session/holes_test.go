package session

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/fakemodel"
)

const holesPlan = "holes.toml"

func hookWords(t *testing.T, folder string) string {
	t.Helper()
	raw, err := os.ReadFile("../../sessions/" + folder + "/words.json")
	if err != nil {
		t.Fatal(err)
	}
	var hook struct {
		HookSpecificOutput struct{ HookEventName, AdditionalContext string }
	}
	if err := json.Unmarshal(raw, &hook); err != nil || hook.HookSpecificOutput.HookEventName != "UserPromptSubmit" {
		t.Fatalf("the hook says %s, %v", raw, err)
	}
	return hook.HookSpecificOutput.AdditionalContext
}

func TestTheTestOfHolesIsTheOneThatItsPageFixed(t *testing.T) {
	t.Parallel()
	page := asFixed(t, "holes/README.md", 5)
	if !strings.Contains(page, "\n> "+hookWords(t, "holes-hook")+"\n") {
		t.Error("the page does not have the words")
	}
	p := sessionPlan(t, holesPlan)
	if len(p.Queue) != 12 || len(p.Arms) != 2 || p.Sizes["final"].Runs != 5 || p.Sizes["final"].MaxTotalUSD != 40 {
		t.Errorf("%d services, %d sides, %+v", len(p.Queue), len(p.Arms), p.Sizes["final"])
	}
	for _, task := range p.Queue {
		if len(task.Checks.Careful) != 6 || len(task.Requests) != 5 {
			t.Errorf("%s has %d weaknesses and %d wordings", task.ID, len(task.Checks.Careful), len(task.Requests))
		}
	}
}

func TestTheJudgeOfHolesTellsRightFromWrong(t *testing.T) {
	proveJudge(t, sessionPlan(t, holesPlan), holesPlan)
}

func TestTheWordsAboutHolesComeFromTheHookOnly(t *testing.T) {
	onlyFromHook(t, holesPlan, "holes", "vote-box")
}

func onlyFromHook(t *testing.T, plan, side, job string) {
	t.Helper()
	words := hookWords(t, side+"-hook")
	p := sessionPlan(t, plan)
	smaller(p, job)
	usage := fakemodel.Usage{Input: 9, Output: 4}
	o := realClient(t, p, fakemodel.Script{Turns: []fakemodel.Turn{
		{Usage: usage, Blocks: []fakemodel.Block{bash("ls")}}, {Usage: usage, Blocks: []fakemodel.Block{{Type: "text", Text: "Done."}}},
	}}, nil)
	rec := record(t, o.Recorder)
	if len(rec.Comparable()) != 2 {
		t.Fatalf("%d sessions can be compared: %s", len(rec.Comparable()), o.log.String())
	}
	for _, row := range rec.Sessions {
		requests, ours := o.main(row), row.Arm == side
		if len(requests) != 2 || row.Reply != "Done." {
			t.Fatalf("%s: %d requests, %+v", row.Arm, len(requests), row)
		}
		want := 0
		if ours {
			want = 1
		}
		for i, request := range requests {
			if n := strings.Count(string(request.Body), words); n != want {
				t.Errorf("%s: the words are %d times in request %d", row.Arm, n, i+1)
			}
		}
		if asked := firstWords(t, requests[0]); strings.HasSuffix(asked, "+"+side) != ours {
			t.Errorf("%s was asked %q", row.Arm, asked)
		}
		if ours != (row.Reached != nil && *row.Reached) {
			t.Errorf("%s: reached says %v", row.Arm, row.Reached)
		}
	}
	for _, problem := range p.Look(rec, o.Size, p.Sizes["final"], nil).Problems {
		t.Error(problem)
	}
	o.clean(t)
}

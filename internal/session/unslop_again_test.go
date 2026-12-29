package session

import (
	"slices"
	"strings"
	"testing"
)

const unslopAgain = "skills/unslop/again.toml"

func TestTheSecondTestOfUnslopIsTheOneThatItsPageFixed(t *testing.T) {
	t.Parallel()
	page, p := asFixed(t, "skills/unslop/again/README.md", 4), sessionPlan(t, unslopAgain)
	first := sessionPlan(t, "skills/unslop/plan.toml")
	for _, task := range p.Queue {
		if !strings.Contains(page, "\n| `"+task.ID+"` | ") {
			t.Errorf("the page does not name %s", task.ID)
		}
		if slices.ContainsFunc(first.Queue, func(old Task) bool { return old.ID == task.ID }) {
			t.Errorf("%s was in the first test", task.ID)
		}
	}
	for _, side := range p.Arms {
		at := slices.IndexFunc(first.Arms, func(old Arm) bool { return old.Name == side.Name })
		if at < 0 {
			t.Fatalf("the first test has no side %s", side.Name)
		}
		old := first.Arms[at]
		if side.Install != old.Install || side.PromptPrefix != old.PromptPrefix || side.PromptSuffix != old.PromptSuffix {
			t.Errorf("%s is not what it was in the first test", side.Name)
		}
	}
	if !strings.Contains(page, strings.TrimSpace(p.Arms[0].PromptSuffix)) {
		t.Error("the page does not have the plain sentence")
	}
}

func TestTheJudgeOfTheSecondTestOfUnslop(t *testing.T) {
	if testing.Short() {
		t.Skip("needs containers")
	}
	proveJudge(t, sessionPlan(t, unslopAgain), "again.toml")
}

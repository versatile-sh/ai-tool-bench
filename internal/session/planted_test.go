package session

import (
	"strings"
	"testing"
)

const (
	slowPrograms = "skills/performance-optimization/work.toml"
	newMessages  = "skills/typescript-best-practices/work.toml"
)

func TestTheTestsOfTwoSkillsAreTheOnesThatTheirPagesFixed(t *testing.T) {
	t.Parallel()
	for path, planted := range map[string]int{slowPrograms: 4, newMessages: 8} {
		folder := strings.TrimSuffix(path, "work.toml")
		page, p := asFixed(t, folder+"README.md", 3), sessionPlan(t, path)
		if len(p.Queue) != 16 || len(p.Arms) != 3 || p.Sizes["final"].Runs != 2 || p.Sizes["pilot"].TooEasyPct != 85 {
			t.Errorf("%s: %d programs, %d sides, %+v", folder, len(p.Queue), len(p.Arms), p.Sizes)
		}
		for _, task := range p.Queue {
			if len(task.Checks.Careful) != planted || len(task.Requests) != 2 {
				t.Errorf("%s has %d planted things and %d wordings", task.ID, len(task.Checks.Careful), len(task.Requests))
			}
			if !strings.Contains(page, "\n| `"+task.ID+"` | ") {
				t.Errorf("%s has no row for %s", folder, task.ID)
			}
		}
		if !strings.Contains(page, "\""+strings.TrimSpace(p.Arms[1].PromptSuffix)+"\"") {
			t.Errorf("%s: the page does not have the plain sentence", folder)
		}
	}
}

func TestTheJudgeOfTheSlowProgramsTellsRightFromWrong(t *testing.T) {
	if testing.Short() {
		t.Skip("needs containers")
	}
	proveJudge(t, sessionPlan(t, slowPrograms), "work.toml")
}

func TestTheJudgeOfTheMessagesTellsRightFromWrong(t *testing.T) {
	if testing.Short() {
		t.Skip("needs containers")
	}
	proveJudge(t, sessionPlan(t, newMessages), "work.toml")
}

func TestTheRealClientGivesTwoSkillsWhatTheirPlansSay(t *testing.T) {
	for _, path := range []string{slowPrograms, newMessages} {
		t.Run(path, func(t *testing.T) { seeSides(t, sessionPlan(t, path)) })
	}
}

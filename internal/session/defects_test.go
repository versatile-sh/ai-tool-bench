package session

import (
	"strings"
	"testing"
)

const defectsPlan = "defects.toml"

func TestTheTestOfDefectsIsTheOneThatItsPageFixed(t *testing.T) {
	t.Parallel()
	page := asFixed(t, "defects/README.md", 6)
	if !strings.Contains(page, "\n> "+hookWords(t, "defects-hook")+"\n") {
		t.Error("the page does not have the words")
	}
	p := sessionPlan(t, defectsPlan)
	if len(p.Queue) != 24 || len(p.Arms) != 2 || p.Sizes["final"].Runs != 5 || p.Sizes["final"].MaxTotalUSD != 12 {
		t.Errorf("%d programs, %d sides, %+v", len(p.Queue), len(p.Arms), p.Sizes["final"])
	}
	for _, task := range p.Queue {
		if len(task.Checks.Works) != 4 || len(task.Requests) != 5 {
			t.Errorf("%s has %d mistakes and %d wordings", task.ID, len(task.Checks.Works), len(task.Requests))
		}
	}
}

func TestTheJudgeOfDefectsTellsRightFromWrong(t *testing.T) {
	proveJudge(t, sessionPlan(t, defectsPlan), defectsPlan)
}

func TestTheWordsAboutDefectsComeFromTheHookOnly(t *testing.T) {
	onlyFromHook(t, defectsPlan, "defects", "ferry-seats")
}

package session

import (
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

func memoryPart(t *testing.T, name string) *Plan {
	t.Helper()
	p := sessionPlan(t, memoryPlan)
	if err := p.Choose(name); err != nil {
		t.Fatal(err)
	}
	return p
}

func withReaders(t *testing.T, spoil func(*Row)) func(*Publication, *Recording) {
	t.Helper()
	return func(p *Publication, rec *Recording) {
		t.Helper()
		jobs, promised := []string{}, map[string]bool{}
		for _, task := range p.Plan.Queue {
			jobs = append(jobs, task.ID)
			promised[task.ID] = task.Checks.Promised != ""
			rec.Tasks.Set(task.ID, TaskText{Requests: []Wording{{ID: "1", Text: freeRequest}}})
		}
		p.Root, p.From = t.TempDir(), t.TempDir()
		p.Readings = readJobs(t, p.Root, PassedFolder, jobs, map[string]bool{usual: true})
		for i := range rec.Sessions {
			row := &rec.Sessions[i]
			row.Request, row.Diff = &Asked{ID: "1"}, row.folder()+"/"+changesFile
			store(t, p.From, row.Diff, usual)
			if promised[row.Task] {
				row.Checks = append(slices.Clone(row.Checks), Verdict{Name: promisedPart, About: Careful, Passed: true})
			}
			spoil(row)
		}
	}
}

func only(t *testing.T, out result.Result, arm, against string) result.Comparison {
	t.Helper()
	at := slices.IndexFunc(out.Comparisons, func(c result.Comparison) bool { return c.Arm == arm && c.Against == against })
	if at < 0 {
		t.Fatalf("nobody compares %s with %s", arm, against)
	}
	return out.Comparisons[at]
}

func TestEachGroupAfterAnEarlierSessionHasACaseOfItsOwn(t *testing.T) {
	whole, ids := sessionPlan(t, memoryPlan), map[string]bool{}
	main := map[string][2]string{"said": {"ai-memory", "own-memory"}, "apart": {"ai-memory", "nothing"}}
	for _, part := range whole.Parts {
		p := memoryPart(t, part.Name)
		c, _ := publishMadeUp(t, p, p.Sizes["first"], withReaders(t, func(*Row) {}))
		if ids[c.ID] || c.Harness.Provisional == "" || !strings.Contains(c.Harness.Agent, p.AgentRelease) {
			t.Errorf("%s: the case %s of the first part says %+v", part.Name, c.ID, c.Harness)
		}
		ids[c.ID] = true
		if len(c.Arms) != len(whole.Arms) {
			t.Fatalf("%s compares %d sides, and the plan has %d", part.Name, len(c.Arms), len(whole.Arms))
		}
		for i, side := range c.Arms {
			planned := whole.Arms[i]
			if side.Name != planned.Name || (side.Role == "candidate") != (planned.Role == "tool") || (side.Role == planned.Role) == (planned.Role == "tool") {
				t.Errorf("%s has %s as %s, and the plan has %s as %s", part.Name, side.Name, side.Role, planned.Name, planned.Role)
			}
			if side.Tool != nil && (side.Tool.Version != planned.Release || side.Tool.SHA256 != whole.Inputs[planned.Name].SHA256) {
				t.Errorf("%s names %+v, and the plan installs %s, %+v", part.Name, side.Tool, planned.Release, whole.Inputs[planned.Name])
			}
		}
		for _, one := range c.Comparisons {
			if asked := main[part.Name] == [2]string{one.Arm, one.Against}; asked != one.Main {
				t.Errorf("%s: %s against %s is a main question: %t", part.Name, one.Arm, one.Against, one.Main)
			}
		}
	}
	if len(ids) != 4 {
		t.Errorf("the plan has %d parts", len(ids))
	}
}

func TestSixPairsProveThatMoreWorkIsRightAndFiveDoNot(t *testing.T) {
	for _, c := range []struct {
		alone   int
		side    string
		verdict string
	}{
		{6, "own-memory", result.QualityBetter},
		{5, "own-memory", result.QualityHeld},
		{7, "ai-memory", result.QualityWorse},
		{6, "ai-memory", result.QualityNotProven},
	} {
		p, left := memoryPart(t, "said"), c.alone
		_, out := publishMadeUp(t, p, p.Sizes["final"], withReaders(t, func(row *Row) {
			if at := slices.IndexFunc(p.Queue, func(task Task) bool { return task.ID == row.Task }); row.Arm == c.side && (row.Run-1)*len(p.Queue)+at < c.alone {
				refusedBy(row)
				left--
			}
		}))
		right, _ := only(t, out, "ai-memory", "own-memory").Outcomes.Get("right answer")
		if left != 0 || right.Verdict != c.verdict || right.Pairs.Pairs != 20 || right.Pairs.Questions != 1 {
			t.Errorf("in %d of 20 pairs only %s is wrong: %q, %+v", c.alone, c.side, right.Verdict, right.Pairs)
		}
	}
}

package report

import (
	"fmt"
	"strings"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

func (p *page) perRight(r result.Result) {
	var rows [][]string
	for _, c := range r.Comparisons {
		for _, one := range c.PerRightResult {
			v, change, ends := one.Value, noData, noData
			if v.ChangePct != nil {
				change = "**" + pct(*v.ChangePct) + "**"
			}
			if v.CI95Pct != nil {
				ends = span(*v.CI95Pct)
			}
			rows = append(rows, []string{
				c.Arm + " vs " + c.Against, one.Key, bought(v.Reference), bought(v.Candidate), change, ends, count(v.Dropped), firstWord(c, v.Verdict),
			})
		}
	}
	if len(rows) == 0 {
		return
	}
	p.paragraph("## What one right result takes")
	p.WriteString(table([]string{"Comparison", "Measure", "Before", "After", "Difference", "95% interval", "Items left out", "In words"}, rows) + "\n")
	p.paragraph("Everything that all runs of a side used, divided by its right results: a failed run costs and gives nothing. " +
		"A large job weighs more here than in the typical change. A wrong result that nobody notices costs more than this number can show. " +
		"[The rule](../docs/METHOD.md#what-one-right-result-takes).")
	for _, c := range r.Comparisons {
		if len(c.PerRightResult) > 0 {
			p.paragraph("Jobs that only one side ever got right, %s vs %s: %s.", c.Arm, c.Against, onlyOne(r, c))
		}
	}
}

func onlyOne(r result.Result, c result.Comparison) string {
	var gained, lost []string
	for _, item := range r.Items {
		if len(c.Outcomes) == 0 {
			break
		}
		check, _ := item.Outcomes.Get(c.Outcomes[0].Key)
		with, _ := check.Get(c.Arm)
		without, _ := check.Get(c.Against)
		switch {
		case with == nil || without == nil || with.Total == 0 || without.Total == 0:
		case with.Passed > 0 && without.Passed == 0:
			gained = append(gained, item.ID)
		case with.Passed == 0 && without.Passed > 0:
			lost = append(lost, item.ID)
		}
	}
	return "only " + c.Arm + ": " + named(gained) + "; only " + c.Against + ": " + named(lost)
}

func named(items []string) string {
	if len(items) == 0 {
		return "none"
	}
	return count(len(items)) + " (" + strings.Join(items, ", ") + ")"
}

func bought(v *float64) string {
	if v == nil {
		return "no right result"
	}
	return number(*v)
}

func firstWord(c result.Comparison, verdict string) string {
	for _, o := range c.Outcomes {
		if o.Value.Verdict == result.QualityWorse {
			return "quality got worse (" + o.Key + "); " + verdict
		}
	}
	return verdict
}

func use(r result.Result, tool string) string {
	for _, a := range r.Arms {
		if a.Name != tool || a.ToolRuns == nil {
			continue
		}
		u := a.ToolRuns
		if u.Used == 0 {
			return fmt.Sprintf("Installed, never used: 0 of %s runs used the tool, so this test says what the installation costs and nothing about the tool. Source: %s.", count(u.Of), u.Where)
		}
		return fmt.Sprintf("%s of %s runs used the tool; all runs are counted here. Source: %s.", count(u.Used), count(u.Of), u.Where)
	}
	return ""
}

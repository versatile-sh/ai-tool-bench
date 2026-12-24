package report

import "github.com/versatile-sh/ai-tool-bench/internal/result"

func (p *page) weighted(r result.Result) {
	var rows [][]string
	for _, c := range r.Comparisons {
		w := c.Weighted
		if w == nil {
			continue
		}
		row := []string{c.Arm + " vs " + c.Against, noData, noData, noData, "**" + w.Withheld + "**", noData, noData}
		if w.ChangePct != nil {
			row = []string{row[0], pct(*w.AttemptsPct), pct(*w.PricePct), pct(*w.TimePct), "**" + pct(*w.ChangePct) + "**", "too few libraries", count(w.Independent)}
			if w.CI95Pct != nil {
				row[5] = span(*w.CI95Pct)
			}
		}
		rows = append(rows, row)
	}
	if len(rows) == 0 {
		return
	}
	p.paragraph("## Quality, price and time together")
	p.WriteString(table([]string{"Comparison", "Attempts for one right result (weight 50)", "Price (30)", "Time (20)", "Together", "95% interval", "Independent items"}, rows) + "\n")
	p.paragraph("Below zero is good for the tool. The three weights were chosen by us before the first session was recorded, and another choice gives another number. " +
		"This is not a bill, and it never puts tools in order. When quality is proven to be lost, there is no number, because no saving makes up for it. [The rule](../docs/WEIGHTS.md).")
}

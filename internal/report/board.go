package report

import (
	"fmt"
	"slices"
	"strings"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

const baseline = "baseline"

func (p *page) harness(r result.Result) {
	h := r.Harness
	independent := "**no**"
	if h.Independent {
		independent = "yes"
	}
	if kind := map[string]string{
		"project": "the project of the tool", "competitor": "a competitor", "outsider": "an outsider", "this-bench": "this benchmark",
	}[h.MeasuredByKind]; kind != "" {
		independent += ": measured by " + kind
	}
	var rows [][]string
	for _, line := range [][2]string{
		{"Test", h.Board}, {"Jobs", h.Tasks}, {"Why each item counts on its own", r.IndependentItems}, {"Runs", h.Runs}, {"Agent", h.Agent}, {"Model", h.Model},
		{"What counts as quality", h.Quality}, {"Who judges", h.Judge}, {"What keeps the sides apart", h.Isolation},
		{"Who measured", h.MeasuredBy}, {"Measured without an interest in the result", independent}, {"Date", h.Date},
		{"Kind of evidence", capitalized(r.Evidence) + ", [what that means](../docs/METHOD.md#two-kinds-of-evidence)"}, {"Limits", r.Limits}, {"Provisional", h.Provisional},
	} {
		if line[1] != "" {
			rows = append(rows, []string{"**" + line[0] + "**", strings.ReplaceAll(line[1], "|", "&#124;")})
		}
	}
	p.paragraph("## How this test is built")
	p.WriteString(table([]string{"", ""}, rows) + "\n")
	for _, warning := range r.Warnings {
		p.paragraph("**Warning.** %s", warning)
	}
}

func (p *page) exhibits(r result.Result, evidence map[string]string) {
	if len(r.Exhibits) == 0 {
		return
	}
	p.paragraph("## What a job looks like")
	for _, e := range r.Exhibits {
		p.paragraph("### %s", e.Title)
		about := ""
		if e.Item != "" {
			about = "Item `" + e.Item + "`. "
		}
		p.paragraph("%sCopied without a change from [its source](%s).", about, e.Source)
		text, found := evidence[e.Text.File]
		switch {
		case e.Text.Withheld != "":
			p.paragraph("%s", withheld(r.ID, e.Text))
		case found:
			p.paragraph("%s", code(text))
		default:
			p.paragraph("[Read the text](evidence/%s/%s).", r.ID, e.Text.File)
		}
	}
}

func (p *page) scoreboard(r result.Result) {
	if len(r.Standings) == 0 {
		return
	}
	header, metrics := []string{"Side", "Quality"}, []string(nil)
	for _, s := range r.Standings {
		for _, name := range s.Scores.Keys() {
			if !slices.Contains(metrics, name) {
				metrics = append(metrics, name)
			}
		}
	}
	for _, name := range metrics {
		header = append(header, name, name+", typical change")
	}
	var rows [][]string
	for _, s := range r.Standings {
		side := s.Arm
		if s.Role == baseline {
			side += " (the reference)"
		}
		row := []string{side, qualities(s.Quality) + misled(r.AnswerChecks, s.Named)}
		for _, name := range metrics {
			value, known := s.Scores.Get(name)
			if !known || value.N == 0 {
				row = append(row, noData, noData)
				continue
			}
			row = append(row, amount(name, value.Total, value.N), changed(value, s.Role))
		}
		rows = append(rows, row)
	}
	p.paragraph("## Scoreboard")
	p.WriteString(table(header, rows) + "\n")
	p.paragraph("Quality comes first: a smaller number is only good when the job is still done. " +
		"Each number is a total over the items that every side has" + aboutShares(metrics, " (in percent, it is their average)") +
		", and each change is against the reference" + reference(r.Arms) + ". " + oneNumber(r) +
		"Runs of the same task resemble each other, so the real uncertainty of a quality score is larger than its interval shows.")
}

func oneNumber(r result.Result) string {
	if !inPairs(r) {
		return ""
	}
	return "The number of a job is the average of the runs that every side has, so each job counts once. "
}

func inPairs(r result.Result) bool { return len(r.Items) > 0 && r.Items[0].Runs != nil }

func reference(arms []result.Arm) string {
	for _, arm := range arms {
		if arm.Role == baseline && arm.Why != "" {
			return ", " + arm.Name + ": " + strings.TrimSuffix(arm.Why, ".")
		} else if arm.Role == baseline {
			return ", " + arm.Name
		}
	}
	return ""
}

func qualities(all result.Ordered[result.Pass]) string {
	if len(all) == 0 {
		return notMeasured
	}
	var parts []string
	var promises result.Count
	for _, q := range all {
		if !q.Value.Promise {
			parts = append(parts, q.Key+": "+passed(q.Value))
			continue
		}
		promises.Total++
		if q.Value.Passed == q.Value.Total {
			promises.Passed++
		}
	}
	if promises.Total > 0 {
		parts = append(parts, "promises kept: "+score(promises))
	}
	return strings.Join(parts, "; ")
}

func misled(checks []result.AnswerCheck, all result.Ordered[result.Named]) string {
	var text string
	for _, check := range checks {
		if own, counted := all.Get(check.Name); counted {
			text += "; " + check.Wrong + ": " + count(own.Wrong) + " of " + count(own.Named) + " named"
		}
	}
	return text
}

func changed(s result.Score, role string) string {
	switch {
	case role == baseline:
		return "the reference"
	case s.OnlyTotals != "":
		return mostlyNone
	case s.ChangePct == nil:
		return noData
	case s.CI95Pct == nil:
		return pct(*s.ChangePct)
	default:
		return fmt.Sprintf("%s (%s)", pct(*s.ChangePct), span(*s.CI95Pct))
	}
}

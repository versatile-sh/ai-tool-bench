package report

import (
	"fmt"
	"strings"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

const (
	noModel       = "none"
	reasonedScore = "thinking tokens"
	timeScore     = "total time in ms"
)

func answers(index result.Index) string {
	var jobs, steps [][]string
	for _, c := range index.Cases {
		part := ""
		if c.Harness.Provisional != "" {
			part = ", " + c.Harness.Provisional
		}
		for _, v := range mainOnes(c) {
			sides := v.Arm + " vs " + v.Against
			if byModel(c) {
				test := fmt.Sprintf("**%s**: [%s](results/%s.md)%s", plain(tool(v)), plain(jobsOf(c)), c.ID, part+noted(c))
				jobs = append(jobs, []string{test, sides, twoScores(v) + without(c), paid(c, v), beside(c, v, reasonedScore), beside(c, v, timeScore), answered(v)})
				continue
			}
			test := fmt.Sprintf("[%s](results/%s.md)%s", plain(c.Title), c.ID, part)
			steps = append(steps, []string{test, sides, ownScore(v), typical(v), v.Label})
		}
	}
	text := ""
	if len(jobs) > 0 {
		text += "**An AI did the work, once with the tool and once without**\n\n" +
			table([]string{"Test", "Comparison", "Right answers, with and without", "Cost", "Reasoning", "Time", "In plain words"}, jobs) + "\n"
	}
	if len(steps) > 0 {
		text += "**One step at a time, judged by a program**\n\n" +
			table([]string{"Test", "Comparison", "Quality with the tool", "Cost or size", "In plain words"}, steps) + "\n"
	}
	return text
}

func mainOnes(c result.IndexCase) []result.IndexVerdict {
	var chosen []result.IndexVerdict
	for _, v := range c.Verdicts {
		if v.Main {
			chosen = append(chosen, v)
		}
	}
	if len(chosen) == 0 && len(c.Verdicts) > 0 {
		return c.Verdicts[:1]
	}
	return chosen
}

func ownScore(v result.IndexVerdict) string {
	if v.Quality == nil {
		return notMeasured
	}
	return score(v.Quality.Candidate.Count)
}

func twoScores(v result.IndexVerdict) string {
	if v.Quality == nil {
		return notMeasured
	}
	return ownScore(v) + " and " + score(v.Quality.Reference.Count)
}

func without(c result.IndexCase) string {
	if c.LeftOut == 0 {
		return ""
	}
	return fmt.Sprintf(", [%s left out](docs/LIMITS.md#the-commands-of-the-agent-can-reach-the-internet)", count(c.LeftOut))
}

func noted(c result.IndexCase) string {
	if c.Note == "" {
		return ""
	}
	return ", " + plain(c.Note)
}

func paid(c result.IndexCase, v result.IndexVerdict) string {
	if v.Metric == price {
		return typical(v)
	}
	return beside(c, v, price)
}

func answered(v result.IndexVerdict) string {
	if v.Metric == price {
		return v.Label
	}
	return fmt.Sprintf("asked about %s, %s: %s", plainMetric(v), typical(v), v.Label)
}

func plainMetric(v result.IndexVerdict) string {
	return strings.TrimSuffix(v.Metric, inPercent)
}

func typical(v result.IndexVerdict) string {
	switch {
	case v.OnlyTotals != "":
		return mostlyNone
	case v.Effect == nil:
		return noData
	}
	return fmt.Sprintf("**%s** (%s)", pct(v.GeomeanChangePct), sure(v.Paired))
}

func beside(c result.IndexCase, v result.IndexVerdict, name string) string {
	if v.Against != original(c.Standings) {
		return noData
	}
	for _, s := range c.Standings {
		if found, ok := s.Scores.Get(name); ok && s.Arm == v.Arm {
			return changed(found, s.Role)
		}
	}
	return notMeasured
}

func folded(title, text string) string {
	return "<details>\n<summary>" + title + "</summary>\n\n" + text + "\n</details>\n\n"
}

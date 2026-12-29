package report

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

func (p *page) answers(r result.Result) {
	if len(r.AnswerChecks) == 0 {
		return
	}
	var ways [][]string
	for _, check := range r.AnswerChecks {
		p.section("Every item: "+check.Name, shownAnswers(r, check.Name))
		ways = append(ways, []string{check.Name, either(check.Patterns)})
		if check.Wrong != "" {
			p.section("Every item: "+check.Wrong, wrongAnswers(r, check.Name))
			ways = append(ways, []string{check.Wrong, either(check.Named) + ", when it is no right answer"})
		}
	}
	header := []string{"Item", "Right answers"}
	some := slices.ContainsFunc(r.Items, func(i result.Item) bool { return len(i.Neutral) > 0 })
	if some {
		header = append(header, "Neither right nor wrong")
	}
	var known [][]string
	for _, i := range r.Items {
		if len(i.Answers) == 0 {
			continue
		}
		row := []string{"`" + i.ID + "`", cell(spelled(i.Answers))}
		if some {
			row = append(row, cell(spelled(i.Neutral)))
		}
		known = append(known, row)
	}
	p.section("The right answers", "They were written down before any side ran.\n\n"+table(header, known)+
		"\nHow a text is searched for them, with the parts of the answer in place of the marks:\n\n"+table([]string{"Check", "Found by"}, ways))
}

func shownAnswers(r result.Result, check string) string {
	header := []string{"Item"}
	for _, arm := range r.Arms {
		header = append(header, arm.Name)
	}
	var rows [][]string
	for _, i := range r.Items {
		counts, checked := i.AnswersShown.Get(check)
		if !checked {
			continue
		}
		wanted, _ := counts.Get("wanted")
		row := []string{"`" + i.ID + "`"}
		for _, arm := range r.Arms {
			shown, _ := counts.Get(arm.Name)
			row = append(row, score(result.Count{Passed: shown, Total: wanted}))
		}
		rows = append(rows, row)
	}
	return table(header, rows)
}

func either(patterns []string) string {
	shown := make([]string, len(patterns))
	for i, pattern := range patterns {
		shown[i] = "<code>" + cell(pattern) + "</code>"
	}
	return strings.Join(shown, " or ")
}

func wrongAnswers(r result.Result, check string) string {
	header := []string{"Item"}
	for _, arm := range r.Arms {
		header = append(header, arm.Name)
	}
	var rows [][]string
	for _, i := range r.Items {
		counts, counted := i.AnswersWrong.Get(check)
		if !counted {
			continue
		}
		row := []string{"`" + i.ID + "`"}
		for _, arm := range r.Arms {
			wrong, _ := counts.Get(arm.Name)
			row = append(row, count(wrong))
		}
		rows = append(rows, row)
	}
	return table(header, rows)
}

func wrongs(r result.Result, c result.Comparison) []string {
	var lines []string
	for _, check := range r.AnswerChecks {
		q, _ := c.Outcomes.Get(check.Name)
		if w := q.Wrong; w != nil {
			lines = append(lines, fmt.Sprintf("%s: %s, against %s; fewer in %s, more in %s, as many in %s of the independent items (coin test %s)",
				check.Wrong, count(w.Candidate), count(w.Reference), count(w.Fewer), count(w.More), count(w.Equal), probability(w.SignTestP)))
		}
	}
	return lines
}

func spelled(answers []result.Answer) string {
	all := make([]string, len(answers))
	for i, answer := range answers {
		parts := make([]string, len(answer))
		for n, part := range answer {
			parts[n] = part.Key + " " + strings.Join(part.Value, " or ")
		}
		all[i] = strings.Join(parts, ", ")
	}
	return strings.Join(all, "; ")
}

func checked(groups result.Ordered[result.Group]) []string {
	var names []string
	for _, g := range groups {
		for _, name := range g.Value.Answers.Keys() {
			if !slices.Contains(names, name) {
				names = append(names, name)
			}
		}
	}
	return names
}

func qualityOf(g result.Group, checks []string) []string {
	if len(checks) == 0 {
		return []string{information(g.Facts)}
	}
	cells := make([]string, len(checks))
	for i, name := range checks {
		q, known := g.Answers.Get(name)
		if !known {
			cells[i] = notMeasured
			continue
		}
		cells[i] = passed(q.Candidate) + ", against " + passed(q.Reference)
	}
	return cells
}

func (p *page) inputs(r result.Result) {
	rows := make([][]string, 0, len(r.Inputs))
	for _, i := range r.Inputs {
		source, pin := i.Value.URL, "`"+cmp.Or(i.Value.Commit, i.Value.SHA256)+"`"
		if size, made := r.Made.Get(i.Key); made {
			source = "made from " + strings.Join(i.Value.From, ", ") + " by <code>" + cell(i.Value.Run) + "</code>"
			pin = fmt.Sprintf("made twice, same text printed; %s files, %s bytes", count(size.Files), number(float64(size.Bytes)))
		}
		if r.Unreleased(i.Value) {
			source = "not released yet"
		}
		rows = append(rows, []string{i.Key, source, pin})
	}
	p.section("Pinned inputs", table([]string{"Input", "Source", "Pin"}, rows))
}

package audit

import (
	"fmt"
	"slices"

	"github.com/versatile-sh/ai-tool-bench/recount/internal/facts"
)

type answerCheck struct {
	Name     string
	Patterns []string
}

func (a *auditor) countsAnswers(name string) bool {
	for _, check := range a.spec.AnswerChecks {
		if check.Name == name {
			return true
		}
	}
	return false
}

func (a *auditor) counted(name string) bool {
	return countsFacts(name) || a.countsAnswers(name)
}

func tables(declared any) []map[string]any {
	switch declared := declared.(type) {
	case []map[string]any:
		return declared
	case []any:
		var rows []map[string]any
		for _, row := range declared {
			if row, ok := row.(map[string]any); ok {
				rows = append(rows, row)
			}
		}
		return rows
	}
	return nil
}

func answersOf(declared any) []facts.Answer {
	var answers []facts.Answer
	for _, row := range tables(declared) {
		answer := facts.Answer{}
		for part, value := range row {
			values, isList := value.([]any)
			if !isList {
				values = []any{value}
			}
			for _, one := range values {
				answer[part] = append(answer[part], fmt.Sprint(one))
			}
		}
		answers = append(answers, answer)
	}
	return answers
}

func (a *auditor) countAnswers(entry node, declared any, texts map[string][]published, read *item) error {
	answers := answersOf(declared)
	if len(answers) == 0 {
		if entry.has("answers") {
			a.report.differ("%s: the case does not declare answers", entry.at("answers").path)
		}
		return nil
	}
	a.repeatAnswers(entry.at("answers"), answers)
	read.answers = map[string]visibleFacts{}
	for _, check := range a.spec.AnswerChecks {
		var finders []facts.Finder
		for _, answer := range answers {
			finder, err := facts.NewFinder(check.Patterns, answer)
			if err != nil {
				return err
			}
			if len(finder) > 0 {
				finders = append(finders, finder)
			}
		}
		shown, shared := entry.at("answers_shown", check.Name), entry.at("answers_shared", check.Name)
		if len(finders) == 0 {
			a.noEntry(entry.at("answers_shown"), check.Name)
			a.noEntry(entry.at("answers_shared"), check.Name)
			continue
		}
		read.answers[check.Name] = a.shownAnswers(shown, shared, finders, texts)
	}
	return nil
}

func (a *auditor) shownAnswers(shown, shared node, finders []facts.Finder, texts map[string][]published) visibleFacts {
	wanted := float64(len(finders))
	counts := visibleFacts{&wanted, map[string]*float64{}, map[string]*float64{}}
	a.report.number(shown.at("wanted"), wanted)
	visible := map[string][]bool{}
	for _, arm := range a.arms {
		if len(texts[arm.Name]) != 1 || texts[arm.Name][0].cut {
			counts.kept[arm.Name] = shown.at(arm.Name).number()
			a.report.skip(shown.at(arm.Name), notAll)
			continue
		}
		visible[arm.Name] = make([]bool, len(finders))
		for i, finder := range finders {
			visible[arm.Name][i] = finder.Shows(texts[arm.Name][0].content)
		}
		kept := float64(facts.Count(visible[arm.Name]))
		counts.kept[arm.Name] = &kept
		a.report.number(shown.at(arm.Name), kept)
	}
	for _, pair := range a.spec.Comparisons {
		counts.shared[pair.name()] = shared.at(pair.name()).number()
	}
	for name, both := range a.sharedFacts(shared, visible, notAll) {
		counts.shared[name] = &both
	}
	return counts
}

func (a *auditor) repeatAnswers(shown node, answers []facts.Answer) {
	entries := shown.list()
	if len(entries) != len(answers) {
		a.report.differ("%s: published %d answers, the case has %d", shown.path, len(entries), len(answers))
		return
	}
	for i, answer := range answers {
		if len(entries[i].keys()) != len(answer) {
			a.report.differ("%s: %d parts, the case has %d", entries[i].path, len(entries[i].keys()), len(answer))
		}
		for part, values := range answer {
			published := []string{}
			for _, value := range entries[i].at(part).list() {
				published = append(published, value.text())
			}
			a.report.verify(fmt.Sprintf("%q", published) == fmt.Sprintf("%q", values), entries[i].at(part).path, fmt.Sprintf("%q", published), fmt.Sprintf("%q", values))
		}
	}
}

func (a *auditor) wantsNothing(name string, member filter) bool {
	return a.countsAnswers(name) && !slices.ContainsFunc(a.items, func(item item) bool {
		return item.factsFor(name).wanted != nil && (member == nil || member(item))
	})
}

func (a *auditor) noEntry(shown node, name string) {
	if shown.has(name) {
		a.report.differ("%s: no answer has the parts of this check", shown.at(name).path)
	}
}

func (a *auditor) groupAnswers(shown node, arm, against string, member filter) {
	for _, name := range shown.keys() {
		if !a.countsAnswers(name) {
			a.report.differ("%s: the case has no check %q", shown.path, name)
		}
	}
	for _, check := range a.spec.AnswerChecks {
		if a.wantsNothing(check.Name, member) {
			a.noEntry(shown, check.Name)
			continue
		}
		if counts, ok := a.factsVersus(check.Name, arm, against, member); ok {
			a.informationBlock(shown.at(check.Name), counts)
		} else if shown.has(check.Name) {
			a.report.skip(shown.at(check.Name), "the answers that both sides show are not published for every item")
		}
	}
}

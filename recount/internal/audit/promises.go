package audit

import (
	"fmt"
	"slices"
	"strings"

	"github.com/versatile-sh/ai-tool-bench/recount/internal/facts"
	"github.com/versatile-sh/ai-tool-bench/recount/internal/promises"
)

type promiseSpec struct {
	Name, Arm, Check, Pattern, Suffix string
	Kinds, Groups                     []string
	Except                            map[string]string
}

func (p promiseSpec) asks(id, group string) bool {
	_, excepted := p.Except[id]
	return !excepted && (len(p.Groups) == 0 || slices.Contains(p.Groups, group))
}

func (a *auditor) mayFail(entry node, arm string) bool {
	before, after := entry.at("exit_codes", a.baseline()).number(), entry.at("exit_codes", arm).number()
	return before != nil && after != nil && *before == 0 && *after != 0 &&
		slices.ContainsFunc(a.spec.Promises, func(promise promiseSpec) bool { return promise.Check == "exit-code" })
}

func (a *auditor) changed(entry node, arm string) bool {
	hooked := slices.ContainsFunc(a.arms, func(spec armSpec) bool { return spec.Name == arm && spec.Hook != "" })
	return !hooked || entry.at("hook_answers", arm).text() != ""
}

func (a *auditor) judgePromises(entry node, declared any, texts map[string][]published, read *item) error {
	read.id, read.promises = entry.at("id").text(), map[string]bool{}
	returned, expected := 0, map[string]bool{}
	for _, promise := range a.spec.Promises {
		if !promise.asks(read.id, read.group) || !a.changed(entry, promise.Arm) {
			continue
		}
		original, output := texts[a.baseline()], texts[promise.Arm]
		shown := entry.at("promises", promise.Name)
		var back *published
		if returnedText := entry.at("returned", promise.Name); !returnedText.absent {
			returned++
			if returnedText.has("file") {
				a.report.text(returnedText.at("file"), fmt.Sprintf("%s.returned-%d.txt", read.id, returned))
			}
			back = a.publishedText(returnedText)
		}
		if len(original) != 1 || len(output) != 1 || original[0].cut || output[0].cut || back != nil && back.cut {
			a.report.skip(shown, notAll)
			if kept, ok := shown.value.(bool); ok {
				read.promises[promise.Name] = kept
			}
			expected[promise.Name] = true
			continue
		}
		kinds, err := kindsOfFacts(declared, original[0].content)
		if err != nil {
			return err
		}
		run := promises.Run{Original: original[0].content, Output: output[0].content, Facts: map[string][]facts.Fact{}}
		for _, kind := range kinds {
			run.Facts[kind.name] = kind.wanted
		}
		before, after := read.exit[a.baseline()], read.exit[promise.Arm]
		run.SameExit = before != nil && after != nil && *before == *after
		if back != nil {
			run.Returned = &back.content
		}
		rule := promises.Promise{Check: promise.Check, Pattern: promise.Pattern, Suffix: promise.Suffix, Kinds: promise.Kinds}
		answer, err := rule.Judge(run)
		switch {
		case err != nil:
			a.report.differ("%s: %v", shown.path, err)
		case answer == promises.NotAsked && run.Returned != nil:
			a.report.differ("%s: a text came back and the promise is not asked here", shown.path)
		case answer != promises.NotAsked:
			expected[promise.Name] = true
			read.promises[promise.Name] = answer == promises.Kept
			a.report.flag(shown, answer == promises.Kept)
		}
	}
	for _, field := range []string{"promises", "returned"} {
		for _, name := range entry.at(field).keys() {
			if !expected[name] {
				a.report.differ("%s: the promise is not asked here", entry.at(field, name).path)
			}
		}
	}
	return nil
}

func (a *auditor) promiseTally(name string) (tally, []string) {
	var count tally
	var broken []string
	for _, item := range a.items {
		kept, asked := item.promises[name]
		if !asked {
			continue
		}
		count.total++
		if kept {
			count.passed++
		} else {
			broken = append(broken, item.id)
		}
	}
	return count, broken
}

func (a *auditor) promises() {
	entries := a.result.at("promises").list()
	a.report.verify(len(entries) == len(a.spec.Promises), "promises", fmt.Sprint(len(entries)), fmt.Sprint(len(a.spec.Promises)))
	declared, _ := a.raw["promises"].([]map[string]any)
	for i := range min(len(entries), len(a.spec.Promises)) {
		count, broken := a.promiseTally(a.spec.Promises[i].Name)
		a.report.echo(entries[i], declared[i])
		a.report.number(entries[i].at("passed"), count.passed)
		a.report.number(entries[i].at("total"), count.total)
		var shown []string
		for _, id := range entries[i].at("broken").list() {
			shown = append(shown, id.text())
		}
		a.report.verify(slices.Equal(shown, broken), entries[i].at("broken").path, strings.Join(shown, ", "), strings.Join(broken, ", "))
	}
}

func (a *auditor) promiseBlocks(shown node, arm string, against bool, block func(node, tally)) (broken, asked int) {
	for _, promise := range a.spec.Promises {
		count, _ := a.promiseTally(promise.Name)
		if promise.Arm != arm || against || count.total == 0 {
			if shown.has(promise.Name) {
				a.report.differ("%s: the promise has no count here", shown.at(promise.Name).path)
			}
			continue
		}
		asked++
		if count.passed < count.total {
			broken++
		}
		if !shown.has(promise.Name) {
			a.report.differ("%s: no %q is published", shown.path, promise.Name)
			continue
		}
		block(shown.at(promise.Name), count)
	}
	return broken, asked
}

func (a *auditor) promiseOutcomes(shown node, arm, against string) (int, int) {
	return a.promiseBlocks(shown, arm, against != a.baseline(), func(shown node, count tally) {
		a.informationBlock(shown, versus{
			reference: tally{count.total, count.total}, candidate: count,
			worse: count.total - count.passed, equal: count.passed,
		})
		a.report.flag(shown.at("reference", "promise"), true)
		a.report.flag(shown.at("candidate", "promise"), true)
	})
}

func (a *auditor) promiseStandings(shown node, arm string) {
	a.promiseBlocks(shown, arm, false, func(shown node, count tally) {
		a.share(shown, count, false)
		a.report.flag(shown.at("promise"), true)
	})
}

func (a *auditor) promisesKept(arm string) string {
	kept, asked := 0, 0
	for _, promise := range a.spec.Promises {
		count, _ := a.promiseTally(promise.Name)
		if promise.Arm != arm || count.total == 0 {
			continue
		}
		asked++
		if count.passed == count.total {
			kept++
		}
	}
	if asked == 0 {
		return ""
	}
	return fmt.Sprintf("promises kept: %d of %d", kept, asked)
}

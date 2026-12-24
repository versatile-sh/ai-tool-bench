package audit

import (
	"math"
	"slices"

	"github.com/versatile-sh/ai-tool-bench/recount/internal/stats"
)

const (
	information = "information still visible"
	inFirstPart = "information in the first 30,000 characters"
	inPreview   = "information in the preview"
	better      = "better"
	held        = "held"
	margin      = 10.0
)

type tally struct {
	passed, total float64
}

func (t tally) percent() float64 {
	return 100 * t.passed / t.total
}

func (t tally) wilson() stats.Share {
	return stats.Wilson(t.passed, t.total)
}

type versus struct {
	reference, candidate tally
	better, worse, equal float64
}

func (a *auditor) hasFacts() bool {
	return slices.ContainsFunc(a.items, func(item item) bool { return item.wanted != nil })
}

func (a *auditor) outcomeNames() []string {
	var names []string
	if a.hasFacts() {
		names = append(names, information)
		for _, metric := range a.sizes {
			switch metric.Name {
			case hostCutMetric:
				names = append(names, inFirstPart)
			case previewMetric:
				names = append(names, inPreview)
			}
		}
	}
	for _, check := range a.spec.AnswerChecks {
		names = append(names, check.Name)
	}
	for _, metric := range a.spec.Metrics {
		if metric.YesNo {
			names = append(names, metric.Name)
		}
	}
	for _, item := range a.items {
		for _, name := range item.outcomeOrder {
			if !slices.Contains(names, name) {
				names = append(names, name)
			}
		}
	}
	return names
}

type visibleFacts struct {
	wanted       *float64
	kept, shared map[string]*float64
}

func (i item) factsFor(name string) visibleFacts {
	switch name {
	case inFirstPart:
		return i.afterCut[hostCutMetric]
	case inPreview:
		return i.afterCut[previewMetric]
	}
	if name != information {
		return i.answers[name]
	}
	return visibleFacts{i.wanted, i.kept, i.shared}
}

func countsFacts(name string) bool {
	return name == information || name == inFirstPart || name == inPreview
}

func (a *auditor) sideTally(name, arm string) tally {
	var sum tally
	for _, item := range a.items {
		sum.passed += item.outcomes[name][arm].passed
		sum.total += item.outcomes[name][arm].total
	}
	return sum
}

func (i item) hasOutcome(name, arm, against string) bool {
	if facts := i.factsFor(name); facts.wanted != nil {
		return *facts.wanted > 0
	}
	return i.outcomes[name][arm].total > 0 && i.outcomes[name][against].total > 0
}

func (a *auditor) outcomes(shown node, arm, against string) (string, []check) {
	first := ""
	var checked []check
	for i, name := range a.outcomeNames() {
		if a.wantsNothing(name, nil) {
			a.noEntry(shown, name)
			continue
		}
		if !shown.has(name) {
			a.report.differ("%s: no %q is published", shown.path, name)
			continue
		}
		one := a.checkOf(shown.at(name), name, arm, against)
		if i == 0 {
			first = one.word
		}
		if a.countsAnswers(name) {
			if counts, ok := a.factsVersus(name, arm, against, nil); ok {
				one.answers = &counts
			}
		}
		checked = append(checked, one)
	}
	return first, checked
}

func (a *auditor) tallies(name, arm, against string) versus {
	var sum versus
	for _, item := range a.items {
		if !item.hasOutcome(name, arm, against) {
			continue
		}
		before, after := item.outcomes[name][against], item.outcomes[name][arm]
		sum.reference.passed += before.passed
		sum.reference.total += before.total
		sum.candidate.passed += after.passed
		sum.candidate.total += after.total
		switch left, right := after.passed*before.total, before.passed*after.total; {
		case left > right:
			sum.better++
		case left < right:
			sum.worse++
		default:
			sum.equal++
		}
	}
	return sum
}

func (a *auditor) checkOf(shown node, name, arm, against string) check {
	one := check{name: name, counted: a.counted(name)}
	switch {
	case one.counted:
		one.word = a.information(shown, name, arm, against)
	case !a.inRuns():
		one.word = a.checks(shown, name, arm, against)
	default:
		word, asked := a.checksInRuns(shown, name, arm, against)
		one.word, one.few, one.loss = word, asked.families < enoughJobs, asked.loss
		if word != notAsked {
			a.judged = append(a.judged, asked)
		}
	}
	return one
}

func (a *auditor) checks(shown node, name, arm, against string) string {
	sum := a.tallies(name, arm, against)
	if sum.reference.total == 0 || sum.candidate.total == 0 {
		a.report.skip(shown, "no item has the outcome on both sides")
		return ""
	}
	a.share(shown.at("reference"), sum.reference, true)
	a.share(shown.at("candidate"), sum.candidate, true)
	low, high := stats.Newcombe(sum.reference.wilson(), sum.candidate.wilson())
	low, high = 100*low, 100*high
	a.report.number(shown.at("difference_points"), points(sum.candidate, sum.reference))
	a.ends(shown.at("ci95_points"), low, high)
	a.report.number(shown.at("margin_points"), margin)
	a.report.number(shown.at("better"), sum.better)
	a.report.number(shown.at("worse"), sum.worse)
	a.report.number(shown.at("equal"), sum.equal)
	a.report.number(shown.at("sign_test_p"), stats.Round(stats.SignTest(int(sum.better), int(sum.worse)), 4))
	word := qualityWord(low, high)
	a.report.text(shown.at("verdict"), word)
	return word
}

func qualityWord(low, high float64) string {
	low, high = stats.Round(low, 1), stats.Round(high, 1)
	switch {
	case low > 0:
		return better
	case high < 0:
		return worse
	case low > -margin:
		return held
	}
	return notProven
}

func points(candidate, reference tally) float64 {
	apart := candidate.percent() - reference.percent()
	rounded := stats.Round(apart, 1)
	if rounded == 0 && candidate.passed*reference.total != reference.passed*candidate.total {
		return math.Copysign(0.1, apart)
	}
	return rounded
}

func (a *auditor) ends(shown node, low, high float64) {
	ends := shown.list()
	if len(ends) != 2 {
		a.report.differ("%s: published %v, expected two numbers", shown.path, shown.value)
		return
	}
	a.report.number(ends[0], stats.Round(low, 1))
	a.report.number(ends[1], stats.Round(high, 1))
}

func (a *auditor) share(shown node, count tally, sampled bool) {
	a.report.number(shown.at("passed"), count.passed)
	a.report.number(shown.at("total"), count.total)
	a.report.number(shown.at("pct"), stats.Round(count.percent(), 1))
	if sampled {
		interval := count.wilson()
		a.ends(shown.at("ci95_pct"), 100*interval.Low, 100*interval.High)
	} else if shown.has("ci95_pct") {
		a.report.differ("%s: a complete count has no interval", shown.at("ci95_pct").path)
	}
}

func (a *auditor) factsVersus(name, arm, against string, member filter) (versus, bool) {
	var sum versus
	for _, item := range a.items {
		facts := item.factsFor(name)
		if facts.wanted == nil || member != nil && !member(item) {
			continue
		}
		before, after, shared := facts.kept[against], facts.kept[arm], facts.shared[arm+" vs "+against]
		if arm == against {
			shared = after
		}
		if before == nil || after == nil || shared == nil {
			return versus{}, false
		}
		sum.reference.total += *facts.wanted
		sum.reference.passed += *before
		sum.candidate.passed += *after
		sum.better += *after - *shared
		sum.worse += *before - *shared
	}
	sum.candidate.total = sum.reference.total
	sum.equal = sum.reference.total - sum.better - sum.worse
	return sum, sum.reference.total > 0
}

func (a *auditor) information(shown node, name, arm, against string) string {
	counts, ok := a.factsVersus(name, arm, against, nil)
	if !ok {
		a.report.skip(shown, "the facts that both sides show are not published for every item")
		return shown.at("verdict").text()
	}
	return a.informationBlock(shown, counts)
}

func (a *auditor) informationBlock(shown node, counts versus) string {
	a.share(shown.at("reference"), counts.reference, false)
	a.share(shown.at("candidate"), counts.candidate, false)
	a.report.number(shown.at("difference_points"), points(counts.candidate, counts.reference))
	a.report.number(shown.at("margin_points"), 0)
	a.report.number(shown.at("better"), counts.better)
	a.report.number(shown.at("worse"), counts.worse)
	a.report.number(shown.at("equal"), counts.equal)
	if shown.has("ci95_points") {
		a.report.differ("%s: a complete count has no interval", shown.at("ci95_points").path)
	}
	word := informationWord(counts)
	a.report.text(shown.at("verdict"), word)
	return word
}

func informationWord(v versus) string {
	switch {
	case v.worse > 0:
		return worse
	case v.better > 0:
		return better
	}
	return held
}

func (a *auditor) readOutcomes(shown node) (map[string]map[string]tally, []string) {
	outcomes := map[string]map[string]tally{}
	for _, name := range shown.keys() {
		outcomes[name] = map[string]tally{}
		for _, arm := range shown.at(name).keys() {
			count := shown.at(name, arm)
			passed, total := count.at("passed").number(), count.at("total").number()
			if passed != nil && total != nil {
				outcomes[name][arm] = tally{*passed, *total}
			}
		}
	}
	return outcomes, shown.keys()
}

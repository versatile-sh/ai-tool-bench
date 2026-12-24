package audit

import (
	"fmt"

	"github.com/versatile-sh/ai-tool-bench/recount/internal/stats"
)

func (a *auditor) standings() {
	entries := map[string]node{}
	for _, entry := range a.result.at("standings").list() {
		entries[entry.at("arm").text()] = entry
	}
	baseline := a.baseline()
	for _, arm := range a.arms {
		entry, ok := entries[arm.Name]
		if !ok {
			a.report.differ("standings: %s has no row", arm.Name)
			continue
		}
		delete(entries, arm.Name)
		a.report.text(entry.at("role"), arm.Role)
		a.standingQuality(entry.at("quality"), arm.Name)
		a.promiseStandings(entry.at("quality"), arm.Name)
		for _, metric := range a.sizes {
			a.standingScore(entry.at("scores", metric.Name), metric.Name, arm.Name, baseline)
		}
	}
	for name := range entries {
		a.report.differ("standings: the case has no side %q", name)
	}
}

func (a *auditor) baseline() string {
	for _, arm := range a.spec.Arms {
		if arm.Role == "baseline" {
			return arm.Name
		}
	}
	return ""
}

func (a *auditor) standingQuality(shown node, arm string) {
	for _, name := range a.outcomeNames() {
		if a.wantsNothing(name, nil) {
			a.noEntry(shown, name)
			continue
		}
		if !shown.has(name) {
			if !a.counted(name) && a.sideTally(name, arm).total == 0 {
				continue
			}
			a.report.differ("%s: no %q is published", shown.path, name)
			continue
		}
		block := shown.at(name)
		if !a.counted(name) {
			if sum := a.sideTally(name, arm); sum.total > 0 {
				a.share(block, sum, true)
			}
			continue
		}
		counts, ok := a.factsVersus(name, arm, arm, nil)
		if !ok {
			a.report.skip(block, "the facts of a text cannot be counted")
			continue
		}
		a.share(block, counts.candidate, false)
	}
}

func (a *auditor) complete(metric string) filter {
	return func(item item) bool {
		for _, arm := range a.arms {
			if value := item.values[metric][arm.Name]; value == nil || *value <= 0 && (*value < 0 || !a.inRuns()) {
				return false
			}
		}
		return true
	}
}

func (a *auditor) measured(metric, arm string) (values []float64, total float64) {
	complete := a.complete(metric)
	for _, item := range a.items {
		if complete(item) {
			values = append(values, *item.values[metric][arm])
			total += *item.values[metric][arm]
		}
	}
	return values, total
}

func (a *auditor) standingScore(shown node, metric, arm, baseline string) {
	complete := a.complete(metric)
	values, total := a.measured(metric, arm)
	if len(values) == 0 {
		a.report.number(shown.at("n"), 0)
		a.expectNone(shown, "no item is measured on every side", "change_pct", "ci95_pct")
		a.report.skip(shown, "no item is measured on every side")
		return
	}
	a.report.number(shown.at("n"), float64(len(values)))
	a.report.rounded(shown.at("total"), total, 4)
	a.report.rounded(shown.at("mean"), total/float64(len(values)), 4)
	a.report.rounded(shown.at("median"), stats.Median(values), 4)
	for name, share := range map[string]float64{"min": 0, "p25": 0.25, "p75": 0.75, "p90": 0.9, "max": 1} {
		a.report.rounded(shown.at(name), stats.Percentile(values, share), 4)
	}
	if arm == baseline {
		a.expectNone(shown, "the baseline has no change", "change_pct", "ci95_pct")
		return
	}
	changed, none := a.change(metric, arm, baseline, complete)
	if none {
		a.report.text(shown.at("only_totals"), mostlyNone)
		a.expectNone(shown, "most jobs have none on both sides", "change_pct", "ci95_pct")
		return
	}
	a.expectNone(shown, "most jobs have any", "only_totals")
	a.report.rounded(shown.at("change_pct"), changed.Typical, 1)
	switch {
	case !a.inRuns():
		a.interval(shown, changed.Values)
	case len(changed.Values) >= fewestValues:
		a.rangeOfRuns(shown, changed.Values)
	default:
		a.expectNone(shown, "no interval below 6 values", "ci95_pct")
	}
}

func (a *auditor) change(metric, arm, against string, member filter) (changed stats.Summary, mostlyNone bool) {
	if a.inRuns() {
		runs := stats.SummariseRuns(a.amountsOf(metric, arm, against, member), a.smallest())
		return runs.Summary, runs.MostlyNone()
	}
	return stats.Summarise(a.pairs(metric, arm, against, member), a.smallest()), false
}

func (a *auditor) expectNone(shown node, why string, fields ...string) {
	for _, field := range fields {
		if shown.has(field) {
			a.report.differ("%s: published %s, and %s", shown.at(field).path, show(shown.at(field).value), why)
			shown.at(field).seen[shown.at(field).path] = true
		}
	}
}

func (a *auditor) exhibits() {
	declared, _ := a.raw["exhibits"].([]map[string]any)
	entries := a.result.at("exhibits").list()
	a.report.verify(len(entries) == len(declared), "exhibits", fmt.Sprint(len(entries)), fmt.Sprint(len(declared)))
	for i := range min(len(entries), len(declared)) {
		a.report.echo(entries[i], declared[i])
		a.publishedText(entries[i].at("text"))
	}
}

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
			if value := item.values[metric][arm.Name]; value == nil || *value <= 0 {
				return false
			}
		}
		return true
	}
}

func (a *auditor) standingScore(shown node, metric, arm, baseline string) {
	pairs := a.pairs(metric, arm, baseline, a.complete(metric))
	if len(pairs) == 0 {
		a.report.skip(shown, "no item is measured on every side")
		return
	}
	summary := stats.Summarise(pairs)
	var values []float64
	for _, pair := range pairs {
		values = append(values, pair.Candidate)
	}
	a.report.number(shown.at("n"), float64(len(pairs)))
	a.report.number(shown.at("total"), stats.Round(summary.CandidateTotal, 4))
	a.report.number(shown.at("mean"), stats.Round(summary.CandidateTotal/float64(len(pairs)), 4))
	a.report.number(shown.at("median"), stats.Round(stats.Median(values), 4))
	for name, share := range map[string]float64{"min": 0, "p25": 0.25, "p75": 0.75, "p90": 0.9, "max": 1} {
		a.report.number(shown.at(name), stats.Round(stats.Percentile(values, share), 4))
	}
	if arm == baseline {
		for _, field := range []string{"change_pct", "ci95_pct"} {
			if shown.has(field) {
				a.report.differ("%s: the baseline has no change", shown.at(field).path)
			}
		}
		return
	}
	a.report.number(shown.at("change_pct"), stats.Round(summary.Typical, 1))
	a.interval(shown, summary.Values)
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

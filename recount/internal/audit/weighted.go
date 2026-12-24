package audit

import (
	"fmt"
	"slices"

	"github.com/versatile-sh/ai-tool-bench/recount/internal/stats"
)

const partMissing = "a part is missing: "

var (
	prices = [][]string{{"cost"}, {"cost in dollars"}}
	times  = [][]string{{"latency in ms"}, {"total time in ms"}}

	withTheModel = [][]string{{"time waiting for the model in ms"}}
)

func (a *auditor) weighted(shown node, one *shownVerdict) {
	candidate := slices.ContainsFunc(a.arms, func(arm armSpec) bool { return arm.Name == one.arm && arm.Role == "candidate" })
	if a.board() != wholeJobs || !candidate || one.against != a.baseline() {
		if !shown.absent {
			a.report.differ("%s: only a candidate against the baseline in whole jobs has it", shown.path)
		}
		return
	}
	jobs, withheld := a.wholeJobs(one)
	if withheld != "" {
		a.report.text(shown.at("withheld"), withheld)
		a.report.number(shown.at("independent"), 0)
		for _, field := range shown.keys() {
			if field != "withheld" && field != "independent" {
				a.report.differ("%s: there is no number", shown.at(field).path)
			}
		}
		return
	}
	if shown.has("withheld") {
		a.report.differ("%s: nothing is missing", shown.at("withheld").path)
	}
	all := stats.Weigh(jobs)
	a.report.number(shown.at("independent"), float64(len(all.Together)))
	for field, logs := range map[string][]float64{
		"attempts_pct": all.Attempts, "price_pct": all.Price, "time_pct": all.Time, "change_pct": all.Together,
	} {
		a.report.number(shown.at(field), stats.Round(stats.Typical(logs), 1))
	}
	a.interval(shown, all.Together)
}

func (a *auditor) wholeJobs(one *shownVerdict) ([]stats.WholeJob, string) {
	if slices.ContainsFunc(one.checks, func(check check) bool { return check.word == worse }) {
		return nil, "loses quality"
	}
	check, price, time := a.firstCheck(), a.firstMeasured(prices), a.firstMeasured(withTheModel)
	switch {
	case check == "":
		return nil, partMissing + "quality"
	case price == nil:
		return nil, partMissing + "price"
	case time == nil:
		return nil, partMissing + "time"
	}
	var jobs []stats.WholeJob
	for _, item := range a.items {
		before, after := item.outcomes[check][one.against], item.outcomes[check][one.arm]
		if before.total == 0 || after.total == 0 {
			return nil, fmt.Sprintf("%squality of %s", partMissing, item.id)
		}
		var sizes [4]float64
		for i, value := range []*float64{
			item.values[price[0]][one.against], item.values[price[0]][one.arm], item.values[time[0]][one.against], item.values[time[0]][one.arm],
		} {
			if value == nil || *value <= 0 {
				return nil, fmt.Sprintf("%sprice or time of %s", partMissing, item.id)
			}
			sizes[i] = *value
		}
		jobs = append(jobs, stats.WholeJob{
			Family: item.family, Reference: stats.Spent{Runs: before.total, Right: before.passed}, Candidate: stats.Spent{Runs: after.total, Right: after.passed},
			ReferencePrice: sizes[0], CandidatePrice: sizes[1], ReferenceMs: sizes[2], CandidateMs: sizes[3],
		})
	}
	return jobs, ""
}

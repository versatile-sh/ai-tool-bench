package audit

import "github.com/versatile-sh/ai-tool-bench/recount/internal/stats"

const wholeJobs = "Whole jobs"

var tokenSums = [][]string{
	{"all tokens"},
	{"input tokens", "output tokens"},
	{"fresh input tokens", "tokens stored in the cache", "tokens read from the cache", "output tokens"},
}

func (a *auditor) firstMeasured(choices [][]string) []string {
	for _, names := range choices {
		present := 0
		for _, name := range names {
			for _, metric := range a.sizes {
				if metric.Name == name {
					present++
				}
			}
		}
		if present == len(names) {
			return names
		}
	}
	return nil
}

func (a *auditor) firstCheck() string {
	for _, metric := range a.spec.Metrics {
		if metric.YesNo {
			return metric.Name
		}
	}
	return ""
}

func (a *auditor) perRightResult(shown node, arm, against string) {
	check := a.firstCheck()
	if a.board() != wholeJobs || check == "" {
		if len(shown.keys()) > 0 {
			a.report.differ("%s: only a whole job with a check of its runs has this number", shown.path)
		}
		return
	}
	for field, choices := range map[string][][]string{
		"tokens": tokenSums, "cost": prices, "time": times,
	} {
		names := a.firstMeasured(choices)
		block := shown.at(field)
		if names == nil {
			if shown.has(field) {
				a.report.differ("%s: the case does not name this measure", block.path)
			}
			continue
		}
		var jobs []stats.Job
		for _, item := range a.items {
			reference, ok := item.spent(names, check, against)
			candidate, both := item.spent(names, check, arm)
			if ok && both {
				jobs = append(jobs, stats.Job{Reference: reference, Candidate: candidate, Family: item.family})
			}
		}
		result := stats.PerRightResult(jobs)
		a.report.number(block.at("n"), float64(len(jobs)))
		a.report.number(block.at("dropped"), float64(len(a.items)-len(jobs)))
		a.report.number(block.at("independent"), float64(result.Families))
		a.report.optional(block.at("reference"), rounded(result.Reference, 4))
		a.report.optional(block.at("candidate"), rounded(result.Candidate, 4))
		a.report.optional(block.at("change_pct"), rounded(result.Change, 1))
		if result.Low != nil {
			a.ends(block.at("ci95_pct"), *result.Low, *result.High)
		} else if block.at("ci95_pct").value != nil {
			a.report.differ("%s: there is no range", block.at("ci95_pct").path)
		}
		a.report.text(block.at("verdict"), result.Words)
	}
}

func rounded(value *float64, digits int) *float64 {
	if value == nil {
		return nil
	}
	short := stats.Round(*value, digits)
	return &short
}

func (i item) spent(names []string, check, arm string) (stats.Spent, bool) {
	runs := i.outcomes[check][arm]
	used := 0.0
	for _, name := range names {
		value := i.means[name][arm]
		if value == nil {
			value = i.values[name][arm]
		}
		if value == nil {
			return stats.Spent{}, false
		}
		used += *value
	}
	return stats.Spent{Used: used, Runs: runs.total, Right: runs.passed}, used > 0 && runs.total > 0
}

func (a *auditor) mean(shown node, read *item, metric, arm string, values []float64) {
	if read.means[metric] == nil {
		read.means[metric] = map[string]*float64{}
	}
	read.means[metric][arm] = shown.number()
	if len(values) == 0 {
		return
	}
	mean := 0.0
	for _, value := range values {
		mean += value / float64(len(values))
	}
	read.means[metric][arm] = &mean
	if shown.value != nil {
		a.report.number(shown, mean)
	}
}

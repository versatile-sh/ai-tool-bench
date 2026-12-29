package audit

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/versatile-sh/ai-tool-bench/recount/internal/stats"
)

const (
	halfLimit  = significant / 2
	enoughJobs = 35

	lostToRanks     = "the signed ranks"
	lostToFirstPart = "the first part of a recording"
	lostToLook      = "the limit for each look"
	lostToQuestions = "the number of questions"
	notAsked        = "not asked"
	noVerdict       = "no verdict"
	mostlyNone      = "in most jobs both sides have none, so only the totals say something"
)

type measure struct {
	block    node
	metric   metricSpec
	alone    string
	coin     float64
	check    bool
	families int
	loss     string
}

func (a *auditor) inRuns() bool { return a.spec.Source.Run != "" }

func (a *auditor) readRuns(entry node, read *item, sessions []session) {
	if !a.inRuns() {
		return
	}
	if entry.has("means") {
		a.report.differ("%s: a recording in pairs has one number for each job", entry.at("means").path)
	}
	var labels []string
	at := map[string]map[string]session{}
	for _, arm := range a.arms {
		at[arm.Name] = map[string]session{}
		for _, one := range sessions {
			if one[a.spec.Source.Arm] != any(cmp.Or(arm.Key, arm.Name)) {
				continue
			}
			label := fmt.Sprint(one[a.spec.Source.Run])
			at[arm.Name][label] = one
			if !slices.Contains(labels, label) {
				labels = append(labels, label)
			}
		}
	}
	slices.SortFunc(labels, func(x, y string) int { return cmp.Or(cmp.Compare(len(x), len(y)), cmp.Compare(x, y)) })
	shown := entry.at("runs")
	published := shown.at("labels").list()
	if len(published) != len(labels) {
		a.report.differ("%s: %d runs are published and the source has %d", shown.path, len(published), len(labels))
		return
	}
	for i, label := range labels {
		a.report.text(published[i], label)
	}
	read.runs = map[string]map[string][]*float64{}
	for _, metric := range a.spec.Metrics {
		read.runs[metric.Name] = map[string][]*float64{}
		for _, arm := range a.arms {
			cells := shown.at("values", metric.Name, arm.Name).list()
			if len(cells) != len(labels) {
				a.report.differ("%s: %s of %s has %d values", shown.path, metric.Name, arm.Name, len(cells))
				continue
			}
			for i, label := range labels {
				value := numberOf(at[arm.Name][label][metric.Field])
				a.report.optional(cells[i], value)
				read.runs[metric.Name][arm.Name] = append(read.runs[metric.Name][arm.Name], value)
			}
		}
	}
}

func numberOf(value any) *float64 {
	switch v := value.(type) {
	case float64:
		return &v
	case bool:
		one := 0.0
		if v {
			one = 1
		}
		return &one
	}
	return nil
}

func (i item) onEverySide(metric string, run int) bool {
	for _, side := range i.runs[metric] {
		if run >= len(side) || side[run] == nil || *side[run] < 0 {
			return false
		}
	}
	return true
}

func (i item) average(metric, arm string) *float64 {
	sum, runs := 0.0, 0.0
	for run, value := range i.runs[metric][arm] {
		if i.onEverySide(metric, run) {
			sum, runs = sum+*value, runs+1
		}
	}
	if runs == 0 {
		return nil
	}
	return new(sum / runs)
}

func (a *auditor) amountsOf(metric, arm, against string, member filter) []stats.Run {
	return a.runsOf(metric, arm, against, member, func(item item, run int) bool { return item.onEverySide(metric, run) })
}

func (a *auditor) runsOf(metric, arm, against string, member filter, counts func(item item, run int) bool) []stats.Run {
	var runs []stats.Run
	for _, item := range a.items {
		if member != nil && !member(item) {
			continue
		}
		before, after := item.runs[metric][against], item.runs[metric][arm]
		for i := range min(len(before), len(after)) {
			run := stats.Run{Job: item.id, Family: item.family}
			if counts == nil || counts(item, i) {
				run.Reference, run.Candidate = before[i], after[i]
			}
			runs = append(runs, run)
		}
	}
	return runs
}

func (a *auditor) compareInRuns(shown node, arm, against string, member filter, deciding bool) *shownVerdict {
	first := &shownVerdict{raw: map[string]string{}, verdict: noData}
	for i, metric := range a.sizes {
		block, higher := shown.at(metric.Name), metric.Better == "higher"
		summary := stats.SummariseRuns(a.amountsOf(metric.Name, arm, against, member), a.smallest())
		a.report.number(block.at("n"), float64(summary.N))
		a.report.number(block.at("dropped"), float64(summary.Empty))
		a.report.number(block.at("independent"), float64(len(summary.Values)))
		if summary.N == 0 {
			a.report.text(block.at("verdict"), noData)
			continue
		}
		checks := block.at("checks")
		a.report.number(checks.at("pairs"), float64(summary.Pairs))
		a.report.number(checks.at("dropped_pairs"), float64(summary.Broken))
		if summary.MostlyNone() {
			a.onlyTotals(block, summary)
			if i == 0 {
				first.verdict = noVerdict
			}
			continue
		}
		a.expectNone(block, "most jobs have any", "only_totals", "jobs_with_any")
		a.sizesOf(block, &summary.Summary, higher)
		result := &shownVerdict{summary: summary.Summary, verdict: tooFew}
		if len(summary.Values) >= fewestValues {
			a.verdictOfRuns(block, summary, result, higher, metric.asked())
		}
		a.report.number(checks.at("signed_rank_p"), stats.Round(summary.SignedRanks, 4))
		if (member != nil || i > 0) && block.has("visible_pct") {
			a.report.differ("%s: only the first metric over all items has it", block.at("visible_pct").path)
		}
		if member == nil {
			a.remember(summary.Summary, arm, against, metric)
		}
		if !metric.asked() {
			a.report.text(block.at("verdict"), notAsked)
			for _, field := range []string{"settled", "says"} {
				if block.has(field) {
					a.report.differ("%s: %s of a metric that is only shown", block.path, field)
				}
			}
			continue
		}
		switch {
		case deciding && i == 0:
			result.raw, result.block, result.metric = first.raw, block, metric
			first = result
		case member == nil:
			first.others = append(first.others, measure{block: block, metric: metric, alone: result.verdict, coin: summary.SignTest})
		default:
			a.report.text(block.at("verdict"), result.verdict)
			a.says(block, metric, result.verdict)
			if i == 0 {
				result.block, result.metric = block, metric
				first.lead = result
			}
		}
	}
	return first
}

func (a *auditor) onlyTotals(block node, summary stats.RunSummary) {
	a.report.rounded(block.at("reference_total"), summary.ReferenceTotal, 4)
	a.report.rounded(block.at("candidate_total"), summary.CandidateTotal, 4)
	a.report.number(block.at("jobs_with_any"), float64(summary.WithAny))
	a.report.text(block.at("only_totals"), mostlyNone)
	a.report.text(block.at("verdict"), noVerdict)
	const why = "most jobs have none on both sides"
	a.expectNone(block, why, "total_change_pct", "median_change_pct", "geomean_change_pct", "ci95_pct", "better", "worse", "equal",
		"sign_test_p", "visible_pct", "most_only", "settled", "stress", "says")
	a.expectNone(block.at("checks"), why, "signed_rank_p", "took_away")
}

func (a *auditor) sizesOf(block node, summary *stats.Summary, higherIsBetter bool) {
	better, worse := direction(summary.Counts, higherIsBetter)
	a.report.rounded(block.at("reference_total"), summary.ReferenceTotal, 4)
	a.report.rounded(block.at("candidate_total"), summary.CandidateTotal, 4)
	a.report.rounded(block.at("total_change_pct"), summary.Total, 1)
	a.report.rounded(block.at("median_change_pct"), summary.Median, 1)
	summary.Typical = a.report.rounded(block.at("geomean_change_pct"), summary.Typical, 1)
	a.report.number(block.at("sign_test_p"), stats.Round(summary.SignTest, 4))
	for field, value := range map[string]int{"better": better, "worse": worse, "equal": summary.Equal} {
		a.report.number(block.at(field), float64(value))
	}
}

func (a *auditor) verdictOfRuns(block node, summary stats.RunSummary, result *shownVerdict, higherIsBetter, asked bool) {
	result.low, result.high = a.rangeOfRuns(block, summary.Values)
	possible := possibleVerdicts(summary.Summary, higherIsBetter)
	result.verdict = settle(possible, summary.Summary, result.low, result.high, higherIsBetter)
	if block.has("stress") {
		result.solid, result.known = a.stress(block.at("stress"), summary.Summary, possible, result.verdict, higherIsBetter)
	}
	if asked {
		result.mostOnly = a.mostOnly(block, summary.Summary, result.low, result.high)
	}
	took := block.at("checks")
	if asked && proven(result.verdict) && !stats.Below(summary.SignedRanks, significant) {
		result.verdict, result.tookAway = notProven, true
		a.report.text(took.at("took_away"), lostToRanks)
	} else if took.has("took_away") {
		a.report.differ("%s: the signed ranks take nothing away", took.path)
	}
}

func (a *auditor) rangeOfRuns(block node, values []float64) (low, high float64) {
	interval, shown := stats.Resample(values).BootstrapT().OnScale(), block.at("ci95_pct")
	ends := shown.list()
	if len(ends) != 2 || ends[0].number() == nil || ends[1].number() == nil {
		a.report.differ("%s: two ends are missing", shown.path)
		return 0, 0
	}
	for i, span := range [][2]float64{interval.LowSpan, interval.HighSpan} {
		ends[i].seen[ends[i].path] = true
		a.report.verify(within(*ends[i].number(), span), ends[i].path, plain(*ends[i].number()), fmt.Sprintf("%.1f to %.1f", span[0], span[1]))
	}
	return *ends[0].number(), *ends[1].number()
}

func (a *auditor) checksInRuns(shown node, name, arm, against string) (string, measure) {
	got := stats.Judge(a.runsOf(name, arm, against, nil, nil))
	before, after := tally{float64(got.ReferenceRight), float64(got.Pairs)}, tally{float64(got.CandidateRight), float64(got.Pairs)}
	block := shown.at("pairs")
	a.report.number(block.at("pairs"), float64(got.Pairs))
	a.report.number(block.at("dropped"), float64(got.Broken))
	a.report.number(shown.at("margin_points"), margin)
	at := slices.IndexFunc(a.spec.Metrics, func(m metricSpec) bool { return m.Name == name })
	asked := at < 0 || a.spec.Metrics[at].asked()
	if got.Pairs == 0 && !asked {
		return a.notAsked(shown, block)
	}
	if got.Pairs == 0 {
		a.report.text(shown.at("verdict"), notProven)
		return notProven, measure{block: shown, metric: metricSpec{Name: name}, alone: notProven, coin: 1, check: true}
	}
	a.share(shown.at("reference"), before, true)
	a.share(shown.at("candidate"), after, true)
	a.report.number(shown.at("difference_points"), points(after, before))
	low := stats.Round(min(got.OverPairs[0], got.OverJobs[0], got.OverFamilies[0]), 1)
	high := stats.Round(max(got.OverPairs[1], got.OverJobs[1], got.OverFamilies[1]), 1)
	a.ends(shown.at("ci95_points"), low, high)
	a.ends(block.at("ci95_over_pairs"), got.OverPairs[0], got.OverPairs[1])
	a.ends(block.at("ci95_over_jobs"), got.OverJobs[0], got.OverJobs[1])
	a.ends(block.at("ci95_over_families"), got.OverFamilies[0], got.OverFamilies[1])
	for field, value := range map[string]int{"better": got.Better, "worse": got.Worse, "equal": got.Equal} {
		a.report.number(shown.at(field), float64(value))
	}
	for field, value := range map[string]int{"jobs": got.Jobs, "independent": got.Families, "only_reference_right": got.OnlyReference, "only_candidate_right": got.OnlyCandidate} {
		a.report.number(block.at(field), float64(value))
	}
	a.report.number(block.at("mcnemar_p"), stats.Round(got.Coin, 4))
	a.report.flag(block.at("general"), got.Families >= enoughJobs)
	a.deepestLoss(block, got.Deepest)
	alone := notProven
	switch {
	case low > 0 && stats.Below(got.Coin, significant):
		alone = better
	case high < 0 && stats.Below(got.Coin, significant):
		alone = worse
	case low > -margin && high >= 0:
		alone = held
	}
	if !asked {
		return a.notAsked(shown, block)
	}
	a.report.text(block.at("alone"), alone)
	return alone, measure{block: shown, metric: metricSpec{Name: name}, alone: alone, coin: got.Coin, check: true, families: got.Families, loss: lossWords(got.Deepest, arm, against)}
}

func (a *auditor) notAsked(shown, block node) (string, measure) {
	a.report.text(block.at("alone"), notAsked)
	a.report.text(shown.at("verdict"), notAsked)
	a.report.number(block.at("questions"), 0)
	a.report.number(block.at("corrected_p"), 0)
	a.lost(block, "")
	return notAsked, measure{alone: notAsked}
}

func lossWords(group *stats.Loss, arm, against string) string {
	if group == nil {
		return "no project has fewer right answers than before"
	}
	of := func(right int, side string) string {
		return grouped(float64(right)) + " of " + grouped(float64(group.Runs)) + side
	}
	return "the largest loss in one project: " + group.Name + ", " + of(group.Before, " right with "+against) + " and " + of(group.After, " with "+arm)
}

func (a *auditor) deepestLoss(block node, group *stats.Loss) {
	shown := block.at("largest_loss")
	if group == nil {
		if block.has("largest_loss") {
			a.report.differ("%s: no project has fewer right answers than before", shown.path)
		}
		return
	}
	a.report.text(shown.at("name"), group.Name)
	for side, right := range map[string]int{"reference": group.Before, "candidate": group.After} {
		a.report.number(shown.at(side, "passed"), float64(right))
		a.report.number(shown.at(side, "total"), float64(group.Runs))
	}
}

func (a *auditor) decideRuns() {
	main := map[string]bool{}
	for _, c := range a.spec.Comparisons {
		if c.Main {
			main[c.name()] = true
		}
	}
	for _, second := range []bool{false, true} {
		var asked []*shownVerdict
		var coins []float64
		for _, shown := range a.verdicts {
			if second == (main[shown.name()] || len(main) == 0) {
				continue
			}
			for _, question := range []*shownVerdict{shown, shown.with, shown.without} {
				if question == nil || question.summary.N == 0 {
					continue
				}
				question.probability = question.summary.SignTest
				if question.verdict == tooFew {
					a.report.text(question.block.at("verdict"), tooFew)
					continue
				}
				asked, coins = append(asked, question), append(coins, question.summary.SignTest)
			}
		}
		limit := halfLimit
		if second {
			limit = significant
		}
		for i, corrected := range stats.Holm(coins) {
			q := asked[i]
			wait := second && a.spec.Source.FirstPart && slices.Contains(a.verdicts, q)
			q.alone, q.questions, q.second = q.verdict, len(asked), second
			q.verdict, q.lostTo = a.settled(q.block, q.alone, coins[i], corrected, limit, len(asked), second, wait)
			q.says = a.says(q.block, q.metric, q.verdict)
		}
	}
	for _, shown := range a.verdicts {
		a.otherMeasures(shown)
		a.state(shown)
	}
}

func (a *auditor) settled(block node, alone string, coin, corrected, limit float64, questions int, second, wait bool) (string, string) {
	word, lost := alone, ""
	if proven(alone) {
		lost = lostBy(coin, corrected, limit)
		if lost == "" && wait {
			lost = lostToFirstPart
		}
	}
	if lost != "" {
		word = notProven
	}
	shown := block.at("settled")
	a.report.text(shown.at("alone"), alone)
	a.report.number(shown.at("questions"), float64(questions))
	a.report.number(shown.at("corrected_p"), stats.Round(corrected, 4))
	if second {
		a.report.flag(shown.at("second"), true)
	} else if shown.has("second") {
		a.report.differ("%s: this is a main question", shown.path)
	}
	a.lost(shown, lost)
	a.report.text(block.at("verdict"), word)
	return word, lost
}

func lostBy(coin, corrected, limit float64) string {
	switch {
	case !stats.Below(coin, limit):
		return lostToLook
	case !stats.Below(corrected, limit):
		return lostToQuestions
	}
	return ""
}

func (a *auditor) lost(shown node, to string) {
	if to != "" {
		a.report.text(shown.at("lost_to"), to)
	} else if shown.has("lost_to") {
		a.report.differ("%s: nothing was lost", shown.at("lost_to").path)
	}
}

func (a *auditor) otherMeasures(shown *shownVerdict) {
	var asked []measure
	var coins []float64
	for _, one := range slices.Concat(shown.others, shown.judged) {
		if one.alone == tooFew {
			a.report.text(one.block.at("verdict"), tooFew)
			continue
		}
		asked, coins = append(asked, one), append(coins, one.coin)
	}
	first := a.spec.Source.FirstPart
	for i, corrected := range stats.Holm(coins) {
		one := asked[i]
		if !one.check {
			word, _ := a.settled(one.block, one.alone, one.coin, corrected, significant, len(asked), true, first)
			a.says(one.block, one.metric, word)
			continue
		}
		word, to := one.alone, ""
		switch {
		case one.alone == notProven:
		case one.alone == worse:
			if to = lostBy(one.coin, corrected, halfLimit); to != "" {
				word = notProven
			}
		case first:
			word, to = notProven, lostToFirstPart
		case !stats.Below(corrected, significant) && one.alone == better:
			word, to = held, lostToQuestions
		}
		block := one.block.at("pairs")
		if slices.ContainsFunc(a.spec.Metrics, func(m metricSpec) bool { return m.Name == one.metric.Name && m.AskedLate }) {
			word = notAsked
			a.report.flag(block.at("asked_late"), true)
		}
		a.report.number(block.at("questions"), float64(len(asked)))
		a.report.number(block.at("corrected_p"), stats.Round(corrected, 4))
		a.lost(block, to)
		a.report.text(one.block.at("verdict"), word)
		for i := range shown.checks {
			if shown.checks[i].name != one.metric.Name {
				continue
			}
			shown.checks[i].word = word
			if word == notAsked {
				shown.checks[i].loss = ""
			}
			if i == 0 && word != notAsked {
				shown.quality = word
			} else if i == 0 {
				shown.quality = ""
			}
		}
	}
}

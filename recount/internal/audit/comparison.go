package audit

import (
	"fmt"
	"maps"
	"math"
	"slices"

	"github.com/versatile-sh/ai-tool-bench/recount/internal/stats"
)

const (
	countedSigns = 20
	nearTheEdge  = "the interval ends so near zero that the seed decides"
)

type filter func(item) bool

type shownVerdict struct {
	entry, block  node
	arm, against  string
	summary       stats.Summary
	raw           map[string]string
	otherSigns    float64
	low, high     float64
	quality       string
	checks        []check
	broken        int
	promised      int
	metric        metricSpec
	probability   float64
	verdict       string
	state, alone  string
	lostTo, says  string
	questions     int
	second        bool
	solid, known  bool
	mostOnly      bool
	tookAway      bool
	with, without *shownVerdict
	lead          *shownVerdict
	parts         map[string]*shownVerdict
	others        []measure
	judged        []measure
}

func (s *shownVerdict) name() string { return s.arm + " vs " + s.against }

func (a *auditor) compare() {
	entries := map[string]node{}
	for _, entry := range a.result.at("comparisons").list() {
		entries[entry.at("arm").text()+" vs "+entry.at("against").text()] = entry
	}
	declared, _ := a.raw["comparisons"].([]map[string]any)
	for i, arms := range a.spec.Comparisons {
		name := arms.Arm + " vs " + arms.Against
		entry, ok := entries[name]
		if !ok {
			a.report.differ("comparisons: %s is not published", name)
			continue
		}
		delete(entries, name)
		a.report.echo(entry, declared[i])
		a.compareOne(entry, arms.Arm, arms.Against)
	}
	for name := range entries {
		a.report.differ("comparisons: the case does not declare %s", name)
	}
	a.decide()
}

func (a *auditor) compareOne(entry node, arm, against string) {
	shown := a.compareMetrics(entry.at("metrics"), arm, against, nil, true)
	shown.entry, shown.arm, shown.against = entry, arm, against
	if a.hasFacts() {
		a.totalFacts(entry, arm, nil)
		a.kindTotals(entry.at("facts_by_kind"), arm)
	}
	if entry.has("exit_codes_preserved") {
		same := 0
		for _, item := range a.items {
			before, after := item.exit[against], item.exit[arm]
			if before != nil && after != nil && *before == *after {
				same++
			}
		}
		a.report.number(entry.at("exit_codes_preserved"), float64(same))
	}
	a.judged = nil
	shown.quality, shown.checks = a.outcomes(entry.at("outcomes"), arm, against)
	shown.judged = a.judged
	shown.broken, shown.promised = a.promiseOutcomes(entry.at("outcomes"), arm, against)
	a.perRightResult(entry.at("per_right_result"), arm, against)
	a.weighted(entry.at("weighted"), shown)
	a.groups(shown)
	a.verdicts = append(a.verdicts, shown)
}

func (a *auditor) firstOutcomeFilter(arm, against string) (string, filter) {
	names := a.outcomeNames()
	if len(names) == 0 {
		return "", nil
	}
	has := func(item item) bool { return item.hasOutcome(names[0], arm, against) }
	hasNot := func(item item) bool { return !has(item) }
	first := a.sizes[0].Name
	if len(a.pairs(first, arm, against, has)) == 0 || len(a.pairs(first, arm, against, hasNot)) == 0 {
		return "", nil
	}
	return names[0], has
}

func (a *auditor) groups(whole *shownVerdict) {
	entry, arm, against := whole.entry, whole.arm, whole.against
	groups := map[string]filter{}
	for _, member := range a.items {
		if name := member.group; name != "" {
			groups[name] = func(item item) bool { return item.group == name }
		}
	}
	outcome, has := a.firstOutcomeFilter(arm, against)
	if has != nil {
		groups["with "+outcome] = has
		groups["without "+outcome] = func(item item) bool { return !has(item) }
	}
	whole.parts = map[string]*shownVerdict{}
	shown := entry.at("groups")
	for _, name := range shown.keys() {
		if groups[name] == nil {
			a.report.differ("%s: no item is in the group %q", shown.path, name)
		}
	}
	for name, member := range groups {
		if !shown.has(name) {
			a.report.differ("%s: the group %q is not published", shown.path, name)
			continue
		}
		split := has != nil && (name == "with "+outcome || name == "without "+outcome)
		part := a.compareMetrics(shown.at(name), arm, against, member, split)
		if split && name == "with "+outcome {
			whole.with = part
		} else if split {
			whole.without = part
		} else {
			whole.parts[name] = part
		}
		a.groupAnswers(shown.at(name, "answers"), arm, against, member)
		if shown.at(name).has("facts_wanted") {
			a.totalFacts(shown.at(name), arm, member)
		}
	}
}

func (a *auditor) totalFacts(shown node, arm string, member filter) {
	wanted, kept := 0.0, 0.0
	for _, item := range a.items {
		if member != nil && !member(item) || item.wanted == nil || item.kept[arm] == nil {
			continue
		}
		wanted += *item.wanted
		kept += *item.kept[arm]
	}
	a.report.number(shown.at("facts_wanted"), wanted)
	a.report.number(shown.at("facts_kept"), kept)
}

func (a *auditor) kindTotals(shown node, arm string) {
	wanted, kept := map[string]float64{}, map[string]float64{}
	for _, item := range a.result.at("items").list() {
		kinds := item.at("facts_by_kind")
		for _, kind := range kinds.keys() {
			all, visible := kinds.at(kind, "wanted").number(), kinds.at(kind, arm).number()
			if all != nil && visible != nil {
				wanted[kind] += *all
				kept[kind] += *visible
			}
		}
	}
	for _, kind := range shown.keys() {
		if _, ok := wanted[kind]; !ok {
			a.report.differ("%s: no item has the kind %q", shown.path, kind)
		}
	}
	for _, kind := range slices.Sorted(maps.Keys(wanted)) {
		a.report.number(shown.at(kind, "facts_wanted"), wanted[kind])
		a.report.number(shown.at(kind, "facts_kept"), kept[kind])
	}
}

func (a *auditor) pairs(metric, arm, against string, member filter) []stats.Pair {
	var pairs []stats.Pair
	for _, item := range a.items {
		before, after := item.values[metric][against], item.values[metric][arm]
		if member != nil && !member(item) || before == nil || after == nil {
			continue
		}
		if pair := (stats.Pair{Reference: *before, Candidate: *after, Family: item.family}); pair.Usable() {
			pairs = append(pairs, pair)
		}
	}
	return pairs
}

func (a *auditor) compareMetrics(shown node, arm, against string, member filter, deciding bool) *shownVerdict {
	if a.inRuns() {
		return a.compareInRuns(shown, arm, against, member, deciding)
	}
	first := &shownVerdict{raw: map[string]string{}, verdict: noData}
	size := 0
	for _, item := range a.items {
		if member == nil || member(item) {
			size++
		}
	}
	for _, metric := range a.sizes {
		block := shown.at(metric.Name)
		pairs := a.pairs(metric.Name, arm, against, member)
		families := len(stats.Families(pairs))
		a.report.number(block.at("n"), float64(len(pairs)))
		if block.has("independent") {
			a.report.number(block.at("independent"), float64(families))
		}
		a.report.number(block.at("dropped"), float64(size-len(pairs)))
		if len(pairs) == 0 {
			if block.has("verdict") {
				a.report.text(block.at("verdict"), noData)
			}
			a.report.skip(block, "no pair is usable")
			continue
		}
		result := a.compareBlock(block, pairs, metric.Better == "higher")
		first.raw[metric.Name] = result.verdict
		if (member != nil || metric.Name != a.sizes[0].Name) && block.has("visible_pct") {
			a.report.differ("%s: only the first metric over all items has it", block.at("visible_pct").path)
		}
		if metric.Name == secondCounter {
			first.otherSigns = result.summary.SignTest
		}
		if member == nil {
			a.remember(result.summary, arm, against, metric)
		}
		if deciding && metric.Name == a.sizes[0].Name {
			result.raw, result.block, result.metric = first.raw, block, metric
			first = result
			continue
		}
		if metric.Name == a.sizes[0].Name {
			result.block, result.metric = block, metric
			first.lead = result
		}
		a.report.text(block.at("verdict"), result.verdict)
		a.says(block, metric, result.verdict)
	}
	return first
}

func (a *auditor) level(shown *shownVerdict) float64 {
	limit := significant
	switch {
	case shown.questions == 0:
		return 0
	case a.inRuns() && !shown.second:
		limit = halfLimit
	case a.inRuns() && a.spec.Source.FirstPart:
		return 0
	}
	return limit / float64(shown.questions)
}

func (a *auditor) smallestVisible(verdict *shownVerdict) {
	metric := a.sizes[0]
	shown, values, higher := verdict.entry.at("metrics", metric.Name, "visible_pct"), verdict.summary.Values, metric.Better == "higher"
	turn, back := stats.Percent, func(percent float64) float64 { return math.Log1p(percent / 100) }
	if a.inRuns() {
		turn, back = stats.FromScale, stats.Place
	}
	direction := -1.0
	if higher {
		direction = 1
	}
	recounted := 0.0
	for _, try := range []struct {
		experiments int
		apart       float64
	}{{500, 0.1}, {4_000, 0.2}} {
		distance, possible := stats.SmallestVisible(values, higher, a.level(verdict), direction*back(direction*100*a.smallest()), try.experiments)
		if possible = possible && (!a.inRuns() || distance < 1); !possible {
			if shown.value != nil {
				a.report.differ("%s: published %s, and so few values prove nothing among %d questions", shown.path, show(shown.value), verdict.questions)
			}
			return
		}
		shown.seen[shown.path] = true
		recounted = turn(direction * distance)
		if published := shown.number(); published != nil && closeTo(*published, math.Log1p(recounted/100), try.apart) {
			a.report.Checked++
			return
		}
	}
	a.report.differ("%s: published %s, recounted about %.1f", shown.path, show(shown.value), recounted)
}

func closeTo(published, distance, apart float64) bool {
	if published <= -100 {
		return false
	}
	rounding := 0.05 / (100 + published)
	return math.Abs(math.Log1p(published/100)-distance) <= apart*math.Abs(distance)+rounding+1e-9
}

func (a *auditor) remember(summary stats.Summary, arm, against string, metric metricSpec) {
	better, worse := direction(summary.Counts, metric.Better == "higher")
	for stat, value := range map[string]float64{
		"total_change_pct":   stats.Round(summary.Total, 1),
		"median_change_pct":  stats.Round(summary.Median, 1),
		"geomean_change_pct": stats.Round(summary.Typical, 1),
		"sign_test_p":        stats.Round(summary.SignTest, 4),
		"better":             float64(better),
		"worse":              float64(worse),
		"equal":              float64(summary.Equal),
		"n":                  float64(summary.N),
		"reference_total":    stats.Round(summary.ReferenceTotal, 4),
		"candidate_total":    stats.Round(summary.CandidateTotal, 4),
	} {
		a.stats[statKey(arm, against, metric.Name, stat)] = value
	}
}

func direction(counts stats.Counts, higherIsBetter bool) (int, int) {
	if higherIsBetter {
		return counts.Higher, counts.Lower
	}
	return counts.Lower, counts.Higher
}

func (a *auditor) compareBlock(block node, pairs []stats.Pair, higherIsBetter bool) *shownVerdict {
	summary := stats.Summarise(pairs, a.smallest())
	better, worse := direction(summary.Counts, higherIsBetter)
	a.report.number(block.at("reference_total"), stats.Round(summary.ReferenceTotal, 4))
	a.report.number(block.at("candidate_total"), stats.Round(summary.CandidateTotal, 4))
	a.report.number(block.at("total_change_pct"), stats.Round(summary.Total, 1))
	a.report.number(block.at("median_change_pct"), stats.Round(summary.Median, 1))
	a.report.number(block.at("geomean_change_pct"), stats.Round(summary.Typical, 1))
	a.report.number(block.at("better"), float64(better))
	a.report.number(block.at("worse"), float64(worse))
	a.report.number(block.at("equal"), float64(summary.Equal))
	a.report.number(block.at("sign_test_p"), stats.Round(summary.SignTest, 4))

	result := &shownVerdict{summary: summary}
	result.low, result.high = a.interval(block, summary.Values)
	possible := possibleVerdicts(summary, higherIsBetter)
	result.verdict = settle(possible, summary, result.low, result.high, higherIsBetter)
	if len(summary.Values) >= fewestValues && block.has("stress") {
		result.solid, result.known = a.stress(block.at("stress"), summary, possible, result.verdict, higherIsBetter)
	}
	result.mostOnly = a.mostOnly(block, summary, result.low, result.high)
	return result
}

func (a *auditor) interval(block node, values []float64) (float64, float64) {
	shown := block.at("ci95_pct")
	if len(values) < fewestValues {
		a.report.verify(shown.value == nil, shown.path, fmt.Sprint(shown.value), "no interval below 6 values")
		return 0, 0
	}
	resamples := stats.Resample(values)
	recounted := resamples.BootstrapT()
	ends := shown.list()
	if len(ends) != 2 || ends[0].number() == nil || ends[1].number() == nil {
		a.report.differ("%s: published %v, expected two numbers", shown.path, shown.value)
		return recounted.Low, recounted.High
	}
	low, high := *ends[0].number(), *ends[1].number()
	for _, end := range ends {
		end.seen[end.path] = true
	}
	switch {
	case holds(recounted, low, high):
		a.report.Checked += 2
	default:
		hint := ""
		if holds(resamples.PlainRedraw(), low, high) {
			hint = "; the published one is the plain redraw, and docs/INTERVALS.md says bootstrap-t"
		}
		a.report.differ("%s: published %s to %s, recounted %.1f to %.1f%s", shown.path, plain(low), plain(high), recounted.Low, recounted.High, hint)
	}
	if recounted.Exact {
		a.report.Exact = append(a.report.Exact, fmt.Sprintf("%s: exact %.2f to %.2f, published %s to %s",
			shown.path, recounted.Low, recounted.High, plain(low), plain(high)))
	}
	return low, high
}

func holds(interval stats.Interval, low, high float64) bool {
	return within(low, interval.LowSpan) && within(high, interval.HighSpan)
}

func within(end float64, span [2]float64) bool {
	slack := func(limit float64) float64 { return 0.05 + 1e-6*math.Abs(limit) }
	return end >= span[0]-slack(span[0]) && end <= span[1]+slack(span[1])
}

func (a *auditor) mostOnly(block node, summary stats.Summary, low, high float64) bool {
	shown := block.at("most_only")
	if len(summary.Values) >= fewestValues && stats.Below(summary.SignTest, significant) && low <= 0 && high >= 0 {
		a.report.flag(shown, true)
		return true
	}
	if block.has("most_only") {
		a.report.differ("%s: the average moved as well, or most examples did not", shown.path)
	}
	return false
}

func (a *auditor) stress(shown node, summary stats.Summary, possible []string, verdict string, higherIsBetter bool) (bool, bool) {
	n := len(summary.Values)
	a.report.number(shown.at("items"), float64(n))
	same := withoutOneFamily(summary, verdict, higherIsBetter)
	removed := shown.at("same_without_one_item")
	switch published := removed.number(); {
	case same.least == same.most:
		a.report.number(removed, float64(same.least))
	case published != nil && *published >= float64(same.least) && *published <= float64(same.most):
		a.report.skip(removed, nearTheEdge)
	default:
		a.report.differ("%s: published %v, recounted between %d and %d", removed.path, removed.value, same.least, same.most)
		removed.seen[removed.path] = true
	}
	steady := len(possible) == 1
	seeds := shown.at("seeds").number()
	if steady && seeds != nil {
		a.report.number(shown.at("same_with_other_seeds"), *seeds)
	} else {
		a.report.skip(shown.at("same_with_other_seeds"), nearTheEdge)
	}
	a.report.skip(shown.at("seeds"), "the number of seeds is a choice of the engine")

	published := a.randomSigns(shown, stats.FlipSigns(summary.Values), n)
	if published == nil {
		return false, false
	}
	agrees := (*published < significant) == proven(verdict)
	a.report.flag(shown.at("flip_test_agrees"), agrees)
	if !steady || (same.least < n && same.most == n) {
		a.report.skip(shown.at("robust"), nearTheEdge)
		return false, false
	}
	solid := same.least == n && agrees
	a.report.flag(shown.at("robust"), solid)
	return solid, true
}

func (a *auditor) randomSigns(shown node, signs stats.RandomSigns, values int) *float64 {
	flip := shown.at("flip_test_p")
	flip.seen[flip.path] = true
	published := flip.number()
	if published == nil {
		a.report.differ("%s: published %v, recounted %.4f", flip.path, flip.value, signs.P)
		return nil
	}
	counted := values <= countedSigns
	a.report.flag(shown.at("flip_test_exact"), counted)
	if counted {
		a.report.number(flip, stats.Round(signs.P, 4))
	} else {
		a.report.verify(signs.Accepts(*published), flip.path, plain(*published), fmt.Sprintf("%.4f, too far for chance", signs.P))
	}
	if signs.Exact {
		a.report.Exact = append(a.report.Exact, fmt.Sprintf("%s: exact %.4g, published %s", flip.path, signs.P, plain(*published)))
	}
	return published
}

func (a *auditor) mainQuestion(shown *shownVerdict) bool {
	return slices.ContainsFunc(a.spec.Comparisons, func(pair comparisonSpec) bool { return pair.Main && pair.name() == shown.name() })
}

func (a *auditor) decide() {
	defer func() {
		for _, shown := range a.verdicts {
			a.smallestVisible(shown)
		}
	}()
	if a.inRuns() {
		a.decideRuns()
		return
	}
	named := slices.ContainsFunc(a.spec.Comparisons, func(pair comparisonSpec) bool { return pair.Main })
	asked := map[bool][]*shownVerdict{}
	for _, shown := range a.verdicts {
		for _, question := range []*shownVerdict{shown, shown.with, shown.without} {
			if question == nil || question.summary.N == 0 {
				continue
			}
			question.second = named && !a.mainQuestion(shown)
			question.probability = question.summary.SignTest
			if a.secondWord(question.raw) != nil {
				question.probability = max(question.probability, question.otherSigns)
			}
			if question.verdict != tooFew {
				asked[question.second] = append(asked[question.second], question)
			}
		}
	}
	for _, questions := range asked {
		var probabilities []float64
		for _, question := range questions {
			probabilities = append(probabilities, question.probability)
		}
		for i, corrected := range stats.Holm(probabilities) {
			a.settle(questions[i], corrected, len(questions))
		}
	}
	for _, shown := range a.verdicts {
		for _, question := range []*shownVerdict{shown, shown.with, shown.without} {
			if question != nil && question.verdict == tooFew {
				a.report.text(question.block.at("verdict"), tooFew)
				a.says(question.block, question.metric, tooFew)
			}
		}
		a.state(shown)
	}
}

func (a *auditor) settle(question *shownVerdict, corrected float64, questions int) {
	alone := question.verdict
	second := a.secondWord(question.raw)
	question.verdict = finalWord(alone, second, corrected)
	question.alone, question.questions = alone, questions
	question.lostTo = whatWasLostTo(alone, second, corrected)
	settled := question.block.at("settled")
	a.report.text(settled.at("alone"), alone)
	if second != nil {
		a.report.text(settled.at("other_counter"), *second)
	}
	a.report.number(settled.at("questions"), float64(questions))
	a.report.number(settled.at("corrected_p"), stats.Round(corrected, 4))
	if question.second || settled.has("second") {
		a.report.flag(settled.at("second"), question.second)
	}
	if question.lostTo != "" {
		a.report.text(settled.at("lost_to"), question.lostTo)
	} else if settled.has("lost_to") {
		a.report.differ("%s: nothing was lost", settled.at("lost_to").path)
	}
	a.report.text(question.block.at("verdict"), question.verdict)
	question.says = a.says(question.block, question.metric, question.verdict)
}

func (a *auditor) secondWord(raw map[string]string) *string {
	if second, ok := raw[secondCounter]; ok && a.sizes[0].Name == "tokens" {
		return &second
	}
	return nil
}

func (s *shownVerdict) saving() *shownVerdict {
	if s.with != nil {
		return s.with
	}
	return s
}

func (a *auditor) state(shown *shownVerdict) {
	shown.state = stateOf(shown.saving().verdict, shown.quality)
	if a.spec.NoSaving != "" {
		shown.state = unclaimed
	}
	a.report.text(shown.entry.at("state"), shown.state)
}

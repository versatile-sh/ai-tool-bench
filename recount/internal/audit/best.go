package audit

import (
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/versatile-sh/ai-tool-bench/recount/internal/stats"
)

type toolSpec struct {
	Name, Version, Input, SHA256 string
	NotCounted                   string `toml:"not_counted"`
}

type candidate struct {
	audited     *auditor
	all         []*auditor
	arm         armSpec
	reference   string
	probability float64
	asked       bool
	corrected   float64
	reason      string
	behind      string
	check, jobs string
	open        string
	openIn      string
	saving      *shownVerdict
	where       *auditor
	missing     []missingKind
}

func (a *auditor) reference() string {
	for _, arm := range a.arms {
		if arm.Role == "baseline" {
			return arm.Name
		}
	}
	return ""
}

func (a *auditor) versus(arm, against string) *shownVerdict {
	for _, shown := range a.verdicts {
		if shown.arm == arm && shown.against == against {
			return shown
		}
	}
	return &shownVerdict{}
}

func (a *auditor) hash(arm armSpec) string {
	if arm.Tool == nil {
		return ""
	}
	if arm.Tool.Input == "" {
		return arm.Tool.SHA256
	}
	input := a.result.at("inputs", arm.Tool.Input)
	return input.at("sha256").text() + input.at("commit").text()
}

func (s *shownVerdict) problem() (check string, clean bool) {
	for _, one := range s.checks {
		if one.word == worse || one.word == notProven {
			return one.name, false
		}
	}
	return "", s.asked()
}

func (s *shownVerdict) asked() bool {
	return slices.ContainsFunc(s.checks, func(one check) bool { return one.word != notAsked })
}

func (s *shownVerdict) firstAsked() check {
	for _, one := range s.checks {
		if one.word != notAsked {
			return one
		}
	}
	return check{}
}

func (c *candidate) simpleWays() []string {
	if c.arm.changesTheJob() {
		return nil
	}
	var names []string
	for _, arm := range c.audited.arms {
		if arm.Role != "control" || arm.Name == c.arm.Name {
			continue
		}
		shown := c.audited.versus(arm.Name, c.reference)
		_, clean := shown.problem()
		if arm.Pasted != "" {
			_, whole := c.textAlone(arm).problem()
			clean = clean && whole
		}
		if arm.Name == "does-nothing" || clean && shown.state == "saves-quality-held" {
			names = append(names, arm.Name)
		}
	}
	return names
}

func (a *auditor) firstPart() bool { return a.result.at("first_part").value == true }

func (c *candidate) decide(audited []*auditor, all []*candidate) {
	shown := c.audited.versus(c.arm.Name, c.reference)
	check, clean := shown.problem()
	switch {
	case c.audited.spec.Function == "" && !c.arm.changesTheJob() && c.arm.Pasted == "":
		c.reason = "mixed"
	case shown.state == "too-few-to-tell" || shown.state == "no-data" || shown.state == "":
		c.reason = "too-few"
	case c.audited.firstPart() && lossOf(shown, shown.entry.at("per_right_result")) == "":
		c.reason = "first-part"
	case !strings.HasPrefix(shown.state, "saves-quality-"):
		c.reason = "no-saving"
	case !clean:
		c.reason, c.check = "no-quality", check
		if c.onlyOne(all) && c.lossWithAName(shown) && c.cheaperJobs(audited) {
			c.reason = "named-loss"
		}
	case !shown.solid:
		c.reason = "fragile"
	}
	if c.reason != "" {
		return
	}
	for _, simple := range c.simpleWays() {
		if c.audited.versus(c.arm.Name, simple).state != "saves-quality-held" {
			c.reason, c.behind = "simpler-way", simple
			return
		}
	}
	if !stats.Below(c.corrected, significant) {
		c.reason = "luck"
		return
	}
	c.reason = "proven"
	c.askWholeJobs(audited)
	if c.check != "" {
		c.reason = "loses-in-whole-jobs"
	} else if c.arm.Pasted != "" {
		c.judgePasted()
	} else if c.jobs == "" {
		c.reason = "candidate"
	} else if c.open != "" {
		c.reason, c.check, c.jobs = "not-held-in-whole-jobs", c.open, c.openIn
	}
}

func (s armSpec) changesTheJob() bool { return s.Sentence+s.Asks != "" }

func (s armSpec) is(other armSpec) bool {
	if s.Sentence != "" || other.Sentence != "" {
		return s.Sentence == other.Sentence
	}
	if s.Tool != nil && other.Tool != nil {
		return s.Tool.Name == other.Tool.Name && s.Tool.Version == other.Tool.Version
	}
	return s.Tool == nil && other.Tool == nil && s.Plain != "" && s.Plain == other.Plain
}

func (c *candidate) askWholeJobs(audited []*auditor) {
	c.wholeJobs(audited, func(a *auditor, shown *shownVerdict) bool {
		right := shown.entry.at("per_right_result")
		if c.check = lossOf(shown, right); c.check != "" {
			c.jobs = a.report.Case
			return false
		}
		if a.answersIn(shown) && (c.arm.Pasted != "" || !a.pastes(c.arm)) {
			c.jobs = a.report.Case
			if first := shown.firstAsked(); c.open == "" && first.word != held && first.word != better {
				c.open, c.openIn = first.name, a.report.Case
			}
		}
		return true
	})
}

func (a *auditor) answersIn(shown *shownVerdict) bool {
	right := shown.entry.at("per_right_result")
	price, time := right.at("cost"), right.at("time")
	if right.value == nil {
		price, time = shown.entry.at("metrics", "cost in dollars"), shown.entry.at("metrics", "total time in ms")
	}
	return !a.firstPart() && shown.asked() && answered(price) && answered(time)
}

func (c *candidate) wholeJobs(audited []*auditor, ask func(*auditor, *shownVerdict) bool) {
	for _, a := range audited {
		model := strings.ToLower(a.result.at("harness", "model").text())
		if !strings.HasPrefix(model, "claude") || a.spec.Pages != "" && c.pages() != "" && a.spec.Pages != c.pages() {
			continue
		}
		for _, arm := range a.arms {
			used := a.result.at("arms").named(arm.Name).at("tool_runs", "used").number()
			if !arm.is(c.arm) || used != nil && *used == 0 {
				continue
			}
			if !ask(a, a.versus(arm.Name, a.reference())) {
				return
			}
		}
	}
}

func (c *candidate) pages() string {
	if c.arm.Pages == "" && c.arm.Pasted != "" {
		return c.audited.spec.Pages
	}
	return c.arm.Pages
}

func answered(block node) bool {
	return block.at("ci95_pct").value != nil || block.at("verdict").text() == "more per right result"
}

func lossOf(shown *shownVerdict, right node) string {
	for _, one := range shown.checks {
		if one.word == worse {
			return one.name
		}
	}
	for _, name := range []string{"cost", "time"} {
		if right.at(name, "verdict").text() == "more per right result" {
			return name + " per right result"
		}
	}
	metrics := shown.entry.at("metrics")
	for _, name := range metrics.keys() {
		price := strings.HasPrefix(name, "cost") || strings.HasPrefix(name, "total time") || strings.HasPrefix(name, "latency")
		if price && metrics.at(name, "verdict").text() == worsens {
			return name
		}
	}
	return ""
}

func (n node) named(name string) node {
	for _, one := range n.list() {
		if one.at("name").text() == name {
			return one
		}
	}
	return node{}
}

func auditBest(root string, audited []*auditor) (*Report, error) {
	report := newReport("best")
	file, err := readResult(filepath.Join(root, "results", "best.json"))
	if os.IsNotExist(err) {
		report.differ("results/best.json is missing")
		return report, nil
	}
	if err != nil {
		return nil, err
	}
	order := slices.SortedStableFunc(slices.Values(audited), func(a, b *auditor) int {
		return int(*a.result.at("order").number() - *b.result.at("order").number())
	})
	all := candidates(order)
	var tested []*candidate
	var probabilities []float64
	for _, c := range all {
		if c.asked {
			tested, probabilities = append(tested, c), append(probabilities, c.probability)
		}
	}
	for i, corrected := range stats.Holm(probabilities) {
		tested[i].corrected = corrected
	}
	for _, c := range all {
		c.decide(order, all)
	}
	ourOwn(order, all)
	oneSideEach(all)
	report.number(file.at("questions"), float64(len(tested)))
	report.text(file.at("kind"), "measured")
	if day := newestDay(audited); day != "" || file.has("recorded") {
		report.text(file.at("recorded"), day)
	}
	for list, belongs := range map[string]func(armSpec) bool{
		"choices":   func(arm armSpec) bool { return arm.Tool != nil && arm.Pasted == "" },
		"plain":     func(arm armSpec) bool { return arm.Plain != "" && arm.Pasted == "" },
		"pasted":    func(arm armSpec) bool { return arm.Pasted != "" },
		"sentences": func(arm armSpec) bool { return arm.Sentence != "" },
	} {
		mine := slices.DeleteFunc(slices.Clone(all), func(c *candidate) bool { return !belongs(c.arm) })
		entries := file.at(list).list()
		if len(entries) != len(mine) {
			report.differ("%s: %d published, recounted %d", list, len(entries), len(mine))
			continue
		}
		for i, c := range mine {
			c.compare(report, entries[i])
		}
	}
	report.skip(file, undescribed)
	return report, nil
}

func candidates(audited []*auditor) []*candidate {
	var all []*candidate
	for _, a := range audited {
		if a.spec.NoSaving != "" {
			continue
		}
		for _, arm := range a.arms {
			single := arm.Pasted != "" || arm.Tool != nil && (a.spec.Function != "" || arm.Tool.Input != "") || arm.Plain != "" && a.spec.Function != ""
			if !arm.changesTheJob() && !single {
				continue
			}
			c := &candidate{audited: a, all: audited, arm: arm, reference: a.reference()}
			first := a.versus(arm.Name, c.reference).saving()
			c.asked = (a.spec.Function != "" || arm.changesTheJob() || arm.Pasted != "") && len(first.summary.Values) >= fewestValues
			c.probability = first.probability
			for _, simple := range c.simpleWays() {
				if other := a.versus(arm.Name, simple).saving(); len(other.summary.Values) >= fewestValues {
					c.probability = max(c.probability, other.probability)
				}
			}
			all = append(all, c)
		}
	}
	return all
}

func (c *candidate) change() float64 {
	change := c.audited.versus(c.arm.Name, c.reference).saving().block.at("geomean_change_pct").number()
	if change == nil {
		return 0
	}
	return *change
}

func oneSideEach(all []*candidate) {
	for _, c := range all {
		for _, other := range all {
			if c.audited == other.audited && c.arm.Asks == other.arm.Asks && c.reason == "proven" && other.reason == "proven" && other.change() < c.change() {
				c.reason, c.behind = "better-side", other.arm.Name
			}
		}
	}
}

func (c *candidate) compare(report *Report, entry node) {
	state := "off"
	switch c.reason {
	case "proven":
		state = "on"
	case "named-loss":
		state = "named_loss"
	}
	c.compareLoss(report, entry)
	tool := toolSpec{}
	if c.arm.Tool != nil {
		tool = *c.arm.Tool
	}
	for field, want := range map[string]string{
		"test": c.audited.report.Case, "side": c.arm.Name, "against": c.reference, "state": state, "reason": c.reason,
	} {
		report.text(entry.at(field), want)
	}
	for field, want := range map[string]string{
		"function": c.functionName(), "pasted": c.arm.Pasted, "behind": c.behind, "check": c.check, "whole_jobs": c.jobs, "not_counted": tool.NotCounted,
		"plain": c.arm.Plain, "sentence": c.arm.Sentence, "asks": c.arm.Asks, "waits": c.arm.Waits, "pages": c.pages(), "tool": tool.Name, "tool_version": tool.Version, "tool_hash": c.downloadHash(),
	} {
		if want != "" || entry.has(field) {
			report.text(entry.at(field), want)
		}
	}
	if c.arm.Ours || entry.has("ours") {
		report.flag(entry.at("ours"), c.arm.Ours)
	}
	c.compareKinds(report, entry, state)
	c.compareRight(report, entry)
	first := c.audited.versus(c.arm.Name, c.reference).saving()
	report.text(entry.at("metric"), first.metric.Name)
	report.number(entry.at("examples"), float64(len(first.summary.Values)))
	report.repeats(entry.at("change_pct"), first.block.at("geomean_change_pct"))
	report.repeats(entry.at("total_change_pct"), first.block.at("total_change_pct"))
	if c.asked {
		report.number(entry.at("corrected_p"), stats.Round(c.corrected, 4))
	} else {
		report.optional(entry.at("corrected_p"), nil)
	}
}

func (c *candidate) compareKinds(report *Report, entry node, state string) {
	shown := c.audited.versus(c.arm.Name, c.reference)
	published := entry.at("kinds").list()
	if c.audited.spec.Function == "" && len(published) == 0 {
		return
	}
	if len(published) != len(shown.parts) {
		report.differ("%s: %d kinds published, recounted %d", c.arm.Name, len(published), len(shown.parts))
		return
	}
	var tested []node
	var chances []float64
	for _, kind := range published {
		part := shown.parts[kind.at("name").text()]
		if part == nil || part.lead == nil {
			report.differ("%s: no item is of the kind %q", c.arm.Name, kind.at("name").text())
			return
		}
		part = part.lead
		items, better := c.itemsOf(kind.at("name").text(), part.metric.Name)
		report.number(kind.at("items"), items)
		report.number(kind.at("better"), better)
		report.number(kind.at("examples"), float64(len(part.summary.Values)))
		report.repeats(kind.at("change_pct"), part.block.at("geomean_change_pct"))
		if len(part.summary.Values) < fewestValues {
			report.optional(kind.at("corrected_p"), nil)
			report.text(kind.at("state"), "off")
			continue
		}
		chance := 1.0
		if part.block.at("verdict").text() == improves {
			chance = part.summary.SignTest
		}
		tested, chances = append(tested, kind), append(chances, chance)
	}
	for i, corrected := range stats.Holm(chances) {
		want := "off"
		if state == "on" && stats.Below(corrected, significant) {
			want = "on"
		}
		report.number(tested[i].at("corrected_p"), stats.Round(corrected, 4))
		report.text(tested[i].at("state"), want)
	}
}

func (c *candidate) itemsOf(kind, metric string) (all, better float64) {
	for _, item := range c.audited.items {
		if item.group != kind {
			continue
		}
		all++
		values := item.values[metric]
		if before, after := values[c.reference], values[c.arm.Name]; before != nil && after != nil && *after < *before {
			better++
		}
	}
	return all, better
}

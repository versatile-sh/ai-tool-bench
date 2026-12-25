package audit

import (
	"fmt"
	"slices"
	"strings"
)

type missingKind struct {
	name     string
	gone, of float64
}

func (c *candidate) onlyOne(all []*candidate) bool {
	for _, other := range all {
		if other != c && other.audited.spec.Function != "" && other.arm.Pasted == "" && other.arm.is(c.arm) {
			return false
		}
	}
	return true
}

func (c *candidate) lossWithAName(shown *shownVerdict) bool {
	for _, one := range shown.checks {
		if one.name != information && (one.word == worse || one.word == notProven) {
			return false
		}
	}
	var sum float64
	kinds := shown.entry.at("facts_by_kind")
	object, _ := kinds.value.(map[string]any)
	for name := range object {
		kept, wanted := kinds.at(name, "facts_kept").number(), kinds.at(name, "facts_wanted").number()
		if kept != nil && wanted != nil && *wanted > *kept {
			c.missing = append(c.missing, missingKind{name, *wanted - *kept, *wanted})
			sum += *wanted - *kept
		}
	}
	kept, wanted := shown.entry.at("facts_kept").number(), shown.entry.at("facts_wanted").number()
	return !c.arm.changesTheJob() && len(c.missing) > 0 && kept != nil && wanted != nil && *wanted-*kept == sum
}

func (c *candidate) cheaperJobs(audited []*auditor) bool {
	lost := false
	c.wholeJobs(audited, func(a *auditor, shown *shownVerdict) bool {
		if lossOf(shown, shown.entry.at("per_right_result")) != "" {
			lost = true
			return false
		}
		if c.saving == nil && a.cheaperIn(shown) {
			c.saving, c.where = shown, a
		}
		return true
	})
	return !lost && c.saving != nil
}

func (a *auditor) cheaperIn(shown *shownVerdict) bool {
	price := shown.entry.at("metrics", "cost in dollars")
	_, held := shown.problem()
	counts := a.spec.NoSaving == "" && a.answersIn(shown) && a.result.at("harness", "tasks").text() != ""
	return counts && held && price.at("verdict").text() == improves && price.at("stress", "robust").value == true
}

func (c *candidate) compareLoss(report *Report, entry node) {
	if c.reason != "named-loss" {
		if entry.has("loss") || entry.has("saving") {
			report.differ("%s: a loss is published, and it is not one that a user can accept", c.arm.Name)
		}
		return
	}
	c.jobs = c.where.report.Case
	parts, sentence := entry.at("loss", "parts").list(), entry.at("loss", "words").text()
	if len(parts) != len(c.missing) {
		report.differ("%s: %d kinds of loss published, recounted %d", c.arm.Name, len(parts), len(c.missing))
		return
	}
	for _, part := range parts {
		at := slices.IndexFunc(c.missing, func(m missingKind) bool { return m.name == part.at("kind").text() })
		if at < 0 {
			report.differ("%s: nothing of the kind %q is missing", c.arm.Name, part.at("kind").text())
			return
		}
		one := c.missing[at]
		report.number(part.at("lost"), one.gone)
		report.number(part.at("of"), one.of)
		if said := fmt.Sprintf("%s of %s %s", inWords(one.gone), inWords(one.of), one.name); !strings.Contains(sentence, said) {
			report.differ("%s: the words do not say %q", c.arm.Name, said)
		}
	}
	saving, price := entry.at("saving"), c.saving.entry.at("metrics", "cost in dollars")
	report.text(saving.at("test"), c.jobs)
	report.text(saving.at("metric"), "cost in dollars")
	report.text(saving.at("jobs"), c.where.result.at("harness", "tasks").text())
	report.text(saving.at("title"), c.where.result.at("title").text())
	report.repeats(saving.at("change_pct"), price.at("geomean_change_pct"))
	report.repeats(saving.at("total_change_pct"), price.at("total_change_pct"))
	report.repeats(saving.at("ci95_pct"), price.at("ci95_pct"))
	report.repeats(saving.at("examples"), price.at("independent"))
}

func inWords(n float64) string {
	if n < 1000 {
		return fmt.Sprintf("%.0f", n)
	}
	return fmt.Sprintf("%d,%03d", int(n)/1000, int(n)%1000)
}

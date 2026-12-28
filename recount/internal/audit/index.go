package audit

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/versatile-sh/ai-tool-bench/recount/internal/stats"
)

var onlyInTheCase = []string{"exit_codes_preserved", "facts_by_kind", "outcomes", "per_right_result", "weighted"}

type decidingVerdict struct {
	audited   *auditor
	shown     *shownVerdict
	corrected float64
}

func (d decidingVerdict) tested() bool {
	return d.shown.saving().verdict != tooFew && d.audited.spec.NoSaving == ""
}

func auditIndex(root string, audited []*auditor) (*Report, error) {
	report := newReport("index")
	index, err := readResult(filepath.Join(root, "results", "index.json"))
	if os.IsNotExist(err) {
		report.differ("results/index.json is missing")
		return report, nil
	}
	if err != nil {
		return nil, err
	}
	deciding := everyComparison(audited)
	correctAll(report, index, deciding)
	entries := map[string]node{}
	last := 0.0
	for _, entry := range index.at("cases").list() {
		entries[entry.at("id").text()] = entry
		if order := entry.at("order").number(); order != nil {
			if *order < last {
				report.differ("%s: the cases are not in order", entry.path)
			}
			last = *order
		}
	}
	for _, a := range audited {
		entry, ok := entries[a.report.Case]
		if !ok {
			report.differ("cases: %s is not in the index", a.report.Case)
			continue
		}
		delete(entries, a.report.Case)
		own := slices.DeleteFunc(slices.Clone(deciding), func(d *decidingVerdict) bool { return d.audited != a })
		indexCase(report, entry, a, own)
	}
	for id := range entries {
		report.differ("cases: the index names %s and no such case counts", id)
	}
	report.skip(index, undescribed)
	if err := auditTotals(report, root, index); err != nil {
		return nil, err
	}
	return report, auditReadme(root, audited, deciding)
}

func auditTotals(report *Report, root string, index node) error {
	tested, luck := index.at("verdicts").number(), index.at("luck")
	savings, survivors, wrong := luck.at("improves").number(), luck.at("survive").number(), luck.at("expected_false").number()
	if tested == nil || savings == nil || survivors == nil || wrong == nil {
		return nil
	}
	for _, name := range []string{"README.md", "docs/METHOD.md"} {
		page, err := readPage(filepath.Join(root, name))
		if err != nil {
			return err
		}
		_, sentence, found := strings.Cut(page, "Over the whole benchmark, ")
		if !found {
			report.unchecked(noTable)
			continue
		}
		sentence, _, _ = strings.Cut(sentence, "\n")
		about := math.Ceil(stats.Round(*wrong*10, 6)) / 10
		expected := fmt.Sprintf("%.0f comparisons were tested and %.0f claim a saving, with or without quality. "+
			"%.0f of these also survive when all %.0f questions are corrected together (Holm). "+
			"At most about %s of the %.0f are expected to be false (Benjamini and Hochberg).",
			*tested, *savings, *survivors, *tested, strconv.FormatFloat(about, 'f', 1, 64), *savings)
		report.verify(sentence == expected, name, strconv.Quote(sentence), strconv.Quote(expected))
	}
	return nil
}

func everyComparison(audited []*auditor) []*decidingVerdict {
	var deciding []*decidingVerdict
	for _, a := range audited {
		for _, shown := range a.verdicts {
			if shown.summary.N > 0 {
				deciding = append(deciding, &decidingVerdict{audited: a, shown: shown})
			}
		}
	}
	return deciding
}

func correctAll(report *Report, index node, deciding []*decidingVerdict) {
	tested := slices.DeleteFunc(slices.Clone(deciding), func(d *decidingVerdict) bool { return !d.tested() })
	probabilities := make([]float64, len(tested))
	for i, one := range tested {
		probabilities[i] = one.shown.saving().probability
	}
	savings, survivors, largest := 0.0, 0.0, 0.0
	for i, corrected := range stats.Holm(probabilities) {
		tested[i].corrected = corrected
		if tested[i].shown.saving().verdict != improves {
			continue
		}
		savings++
		largest = max(largest, probabilities[i])
		if stats.Below(corrected, significant) {
			survivors++
		}
	}
	report.number(index.at("verdicts"), float64(len(tested)))
	report.number(index.at("luck", "improves"), savings)
	report.number(index.at("luck", "survive"), survivors)
	report.number(index.at("luck", "expected_false"), stats.Round(min(savings, largest*float64(len(tested))), 2))
}

func indexCase(report *Report, entry node, a *auditor, deciding []*decidingVerdict) {
	for _, field := range []string{"id", "title", "question", "evidence", "order", "harness", "standings"} {
		report.repeats(entry.at(field), a.result.at(field))
	}
	report.number(entry.at("items"), float64(len(a.items)))
	verdicts := entry.at("verdicts").list()
	if len(verdicts) != len(deciding) {
		report.differ("%s: %d verdicts, recounted %d", entry.path, len(verdicts), len(deciding))
		return
	}
	for i, verdict := range verdicts {
		indexVerdict(report, verdict, a, deciding[i])
	}
}

func indexVerdict(report *Report, entry node, a *auditor, deciding *decidingVerdict) {
	shown := deciding.shown
	report.text(entry.at("metric"), a.sizes[0].Name)
	for _, field := range shown.block.keys() {
		report.repeats(entry.at(field), shown.block.at(field))
	}
	for _, field := range shown.entry.keys() {
		if field != "metrics" && field != "groups" && (entry.has(field) || !slices.Contains(onlyInTheCase, field)) {
			report.repeats(entry.at(field), shown.entry.at(field))
		}
	}
	if len(shown.checks) > 0 && shown.quality != "" {
		report.repeats(entry.at("quality"), shown.entry.at("outcomes", shown.checks[0].name))
	} else if entry.has("quality") {
		report.differ("%s: no check of the quality was made", entry.at("quality").path)
	}
	if runs := a.result.at("arms").named(shown.arm).at("tool_runs"); runs.value != nil || entry.has("tool_runs") {
		report.repeats(entry.at("tool_runs"), runs)
	}
	report.text(entry.at("label"), shown.sentence())
	if shown.known {
		report.text(entry.at("strength"), shown.strength())
	}
	for name, part := range map[string]*shownVerdict{"checked": shown.with, "unchecked": shown.without} {
		for _, field := range entry.at(name).keys() {
			if part != nil && part.block.has(field) {
				report.repeats(entry.at(name, field), part.block.at(field))
			}
		}
		if part != nil && !entry.has(name) {
			report.differ("%s: the group %q is not published", entry.path, name)
		}
	}
	if !deciding.tested() {
		report.number(entry.at("corrected_p"), 1)
		report.flag(entry.at("holds_after_correction"), true)
		return
	}
	report.number(entry.at("corrected_p"), stats.Round(deciding.corrected, 4))
	report.flag(entry.at("holds_after_correction"), !proven(shown.saving().verdict) || stats.Below(deciding.corrected, significant))
}

package audit

import (
	"fmt"
	"math"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/versatile-sh/ai-tool-bench/recount/internal/stats"
)

const theReference = "the reference"

type readmeTables struct {
	text string
}

func (t readmeTables) row(id string, columns int, second string) []string {
	for line := range strings.Lines(t.text) {
		cells := strings.Split(strings.Trim(strings.TrimSpace(line), "|"), "|")
		for i := range cells {
			cells[i] = strings.TrimSpace(cells[i])
		}
		if len(cells) == columns && strings.HasSuffix(cells[0], "["+id+"](results/"+id+".md)") && cells[1] == second {
			return cells
		}
	}
	return nil
}

func auditReadme(root string, audited []*auditor, deciding []*decidingVerdict) error {
	readme, err := readPage(filepath.Join(root, "README.md"))
	if err != nil {
		return err
	}
	_, text, found := strings.Cut(readme, "<!-- results:start -->")
	text, _, _ = strings.Cut(text, "<!-- results:end -->")
	tables := readmeTables{text}
	for _, a := range audited {
		if !found {
			a.report.unchecked(noTable)
			continue
		}
		for _, arm := range a.arms {
			a.sideRow(tables, arm.Name)
		}
	}
	for _, one := range deciding {
		if found {
			one.verdictRow(tables)
		}
	}
	return nil
}

func (a *auditor) cells(row []string, name string, from int, expected []string) {
	where := "README.md, " + a.spec.ID + ", " + name
	if row == nil {
		a.report.differ("%s: there is no such row", where)
		return
	}
	for i, want := range expected {
		a.report.verify(row[from+i] == want, where, row[from+i], want)
	}
}

func (a *auditor) sideRow(tables readmeTables, arm string) {
	first, baseline := a.sizes[0].Name, a.baseline()
	pairs := a.pairs(first, arm, baseline, a.complete(first))
	if len(pairs) == 0 {
		a.report.unchecked("no item is measured on every side")
		return
	}
	summary := stats.Summarise(pairs)
	change, words := theReference, theReference
	if arm != baseline {
		change, words = percent(summary.Typical), "no verdict against the reference"
		if len(summary.Values) >= fewestValues {
			low, high := a.publishedRange(arm)
			change += " (" + percent(low) + " to " + percent(high) + ")"
		}
		for _, shown := range a.verdicts {
			if shown.arm == arm && shown.against == baseline {
				change += shown.splitWords()
				words = shown.sentence()
			}
		}
	}
	row, total := tables.row(a.spec.ID, 6, arm), first+": "+grouped(stats.Round(summary.CandidateTotal, 4))
	if row != nil && roundsTo(strings.TrimPrefix(row[3], first+": "), summary.CandidateTotal) {
		total = row[3]
	}
	a.cells(row, arm, 2, []string{a.qualityCell(arm), total, change, words})
}

func roundsTo(shown string, value float64) bool {
	number, err := strconv.ParseFloat(strings.ReplaceAll(shown, ",", ""), 64)
	_, decimals, _ := strings.Cut(shown, ".")
	apart := math.Abs(number - value)
	return err == nil && apart <= 0.5*math.Pow10(-len(decimals))+1e-9 && apart <= 1e-5*math.Abs(value)
}

func (a *auditor) publishedRange(arm string) (float64, float64) {
	for _, entry := range a.result.at("standings").list() {
		if entry.at("arm").text() != arm {
			continue
		}
		ends := entry.at("scores", a.sizes[0].Name, "ci95_pct").list()
		if len(ends) == 2 && ends[0].number() != nil && ends[1].number() != nil {
			return *ends[0].number(), *ends[1].number()
		}
	}
	return 0, 0
}

func (a *auditor) qualityCell(arm string) string {
	var checks []string
	for _, name := range a.outcomeNames() {
		if a.counted(name) {
			if counts, ok := a.factsVersus(name, arm, arm, nil); ok {
				count := counts.candidate
				checks = append(checks, fmt.Sprintf("%s: %s of %s (%s)", name, grouped(count.passed), grouped(count.total), share(count.percent())))
			}
			continue
		}
		if count := a.sideTally(name, arm); count.total > 0 {
			interval := count.wilson()
			checks = append(checks, fmt.Sprintf("%s: %s of %s (%s, interval %s to %s)", name, grouped(count.passed), grouped(count.total),
				share(count.percent()), share(100*interval.Low), share(100*interval.High)))
		}
	}
	if promised := a.promisesKept(arm); promised != "" {
		checks = append(checks, promised)
	}
	if len(checks) == 0 {
		return "not measured"
	}
	return strings.Join(checks, "; ")
}

func (d *decidingVerdict) verdictRow(tables readmeTables) {
	a, shown := d.audited, d.shown
	quality, interval := shown.quality, "too few items"
	if quality == "" {
		quality = "not measured"
	}
	if len(shown.summary.Values) >= fewestValues {
		interval = percent(shown.low) + " to " + percent(shown.high)
	}
	better, worse := direction(shown.summary.Counts, a.sizes[0].Better == "higher")
	expected := []string{
		quality, a.sizes[0].Name, "**" + percent(shown.summary.Typical) + "**" + shown.splitWords(), interval,
		fmt.Sprintf("%d / %d / %d", better, worse, shown.summary.Equal), "**" + shown.sentence() + "**",
	}
	row := tables.row(a.spec.ID, 10, shown.name())
	a.cells(row, shown.name(), 2, expected)
	if row == nil {
		return
	}
	if shown.known || len(shown.summary.Values) < fewestValues {
		a.cells(row, shown.name(), 8, []string{shown.strength()})
	} else {
		a.report.unchecked(nearTheEdge)
	}
	a.cells(row, shown.name(), 9, []string{d.survives()})
}

func (d *decidingVerdict) survives() string {
	switch {
	case d.audited.spec.NoSaving != "":
		return "no saving is claimed"
	case !d.tested() || !proven(d.shown.saving().verdict):
		return "nothing was proven"
	case d.corrected < significant:
		return "yes"
	}
	return "**no**"
}

func (s *shownVerdict) splitWords() string {
	if !s.split() {
		return ""
	}
	return "; " + percent(s.with.summary.Typical) + " where quality was checked, " + percent(s.without.summary.Typical) + " elsewhere"
}

func share(value float64) string {
	return fmt.Sprintf("%.1f%%", stats.Round(value, 1))
}

func percent(value float64) string {
	if rounded := stats.Round(value, 1); rounded != 0 {
		return fmt.Sprintf("%+.1f%%", rounded)
	}
	return "0.0%"
}

func grouped(value float64) string {
	whole, rest, broken := strings.Cut(strconv.FormatFloat(value, 'f', -1, 64), ".")
	for at := len(whole) - 3; at > 0; at -= 3 {
		whole = whole[:at] + "," + whole[at:]
	}
	if broken {
		return whole + "." + rest
	}
	return whole
}

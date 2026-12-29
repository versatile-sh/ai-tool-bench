// Package audit recomputes the published numbers of each case and reports every difference.
package audit

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/BurntSushi/toml"
)

const (
	fromTable   = "the value comes from a table that is not published here"
	undescribed = "the documents do not say how the field is computed"

	ordinarySmallest = 0.01
)

type armSpec struct {
	Name, Role, Run, Hook, Key, Plain, Sentence, Asks, Pasted, Waits, Pages string
	Ours                                                                    bool
	Tool                                                                    *toolSpec
	ToolRuns                                                                *toolRuns `toml:"tool_runs"`
}

type comparisonSpec struct {
	Arm, Against string
	Main         bool
}

func (c comparisonSpec) name() string { return c.Arm + " vs " + c.Against }

type metricSpec struct {
	Name, Better, Field string
	YesNo               bool `toml:"yes_no"`
	Question            *bool
	AskedLate           bool `toml:"asked_late"`
}

func (m metricSpec) asked() bool { return m.Question == nil || *m.Question }

func (m metricSpec) share() bool { return strings.HasSuffix(m.Field, "_pct") }

func (c caseFile) reads(field string) bool {
	return slices.ContainsFunc(c.Metrics, func(m metricSpec) bool { return m.Field == field })
}

type claimSpec struct {
	Arm, Against, Metric, Stat string
	Published, Tolerance       float64
}

type caseFile struct {
	ID           string
	ExpectItems  int           `toml:"expect_items"`
	Smallest     *float64      `toml:"smallest_change"`
	AnswerChecks []answerCheck `toml:"answer_checks"`
	NoSaving     string        `toml:"no_saving"`
	Apart        string
	Function     string
	Pages        string
	Promises     []promiseSpec
	Source       sourceSpec
	Arms         []armSpec
	Metrics      []metricSpec
	Claims       []claimSpec
	Comparisons  []comparisonSpec
	Items        []map[string]any
}

func (a *auditor) smallest() float64 {
	if a.spec.Smallest == nil {
		return ordinarySmallest
	}
	return *a.spec.Smallest
}

type item struct {
	id            string
	promises      map[string]bool
	group, family string
	values, means map[string]map[string]*float64
	wanted        *float64
	kept, shared  map[string]*float64
	afterCut      map[string]visibleFacts
	answers       map[string]visibleFacts
	exit          map[string]*float64
	outcomes      map[string]map[string]tally
	outcomeOrder  []string
	runs          map[string]map[string][]*float64
}

type auditor struct {
	root     string
	counters Counters
	spec     caseFile
	raw      map[string]any
	result   node
	report   *Report
	arms     []armSpec
	sizes    []metricSpec
	items    []item
	sessions map[string][]session
	named    map[string]bool
	closed   bool
	stats    map[string]float64
	verdicts []*shownVerdict
	judged   []measure
	kept     keptRecording
}

// All recomputes every case and the index that repeats them. A case that stands apart has no place in the index.
func All(root string, counters Counters) ([]*Report, error) {
	ids, err := cases(root)
	if err != nil {
		return nil, err
	}
	var reports []*Report
	var audited []*auditor
	for _, id := range ids {
		a, err := auditCase(root, id, counters)
		if err != nil {
			return nil, err
		}
		reports = append(reports, a.report)
		if a.result.value != nil && a.spec.Apart == "" {
			audited = append(audited, a)
		}
	}
	index, err := auditIndex(root, audited)
	if err != nil {
		return nil, err
	}
	best, err := auditBest(root, audited)
	if err != nil {
		return nil, err
	}
	return append(reports, index, best), nil
}

func cases(root string) ([]string, error) {
	declared, err := filepath.Glob(filepath.Join(root, "cases", "*", "case.toml"))
	if err != nil {
		return nil, err
	}
	results, err := filepath.Glob(filepath.Join(root, "results", "*.json"))
	if err != nil {
		return nil, err
	}
	var ids []string
	for _, path := range declared {
		var waits struct {
			Draft bool `toml:"draft"`
		}
		if _, err := toml.DecodeFile(path, &waits); err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		if !waits.Draft {
			ids = append(ids, filepath.Base(filepath.Dir(path)))
		}
	}
	for _, path := range results {
		if id := strings.TrimSuffix(filepath.Base(path), ".json"); id != "index" && id != "best" {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return nil, fmt.Errorf("no case found in %s", root)
	}
	slices.Sort(ids)
	return slices.Compact(ids), nil
}

func auditCase(root, id string, counters Counters) (*auditor, error) {
	a := &auditor{
		root: root, counters: counters, report: newReport(id),
		named: map[string]bool{}, stats: map[string]float64{},
	}
	path := filepath.Join(root, "cases", id, "case.toml")
	for _, target := range []any{&a.spec, &a.raw} {
		if _, err := toml.DecodeFile(path, target); os.IsNotExist(err) {
			a.report.differ("cases/%s/case.toml is missing", id)
			return a, nil
		} else if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
	}
	for _, metric := range a.spec.Metrics {
		if !metric.YesNo {
			a.sizes = append(a.sizes, metric)
		}
	}
	if len(a.sizes) == 0 {
		return nil, fmt.Errorf("%s: no metric to compare", path)
	}
	result, err := readResult(filepath.Join(root, "results", id+".json"))
	if os.IsNotExist(err) {
		a.report.differ("results/%s.json is missing", id)
		return a, nil
	}
	if err != nil {
		return nil, err
	}
	a.result = result
	return a, a.run()
}

func (a *auditor) run() error {
	a.declarations()
	if err := a.readSource(); err != nil {
		return err
	}
	if err := a.readItems(); err != nil {
		return err
	}
	if err := a.recording(); err != nil {
		return err
	}
	if err := a.examples(); err != nil {
		return err
	}
	a.promises()
	a.exhibits()
	a.standings()
	a.compare()
	a.claims()
	if err := a.pages(); err != nil {
		return err
	}
	a.report.skip(a.result, undescribed)
	return a.unnamedTexts()
}

func (a *auditor) declarations() {
	for _, field := range []string{"id", "title", "note", "question", "limits", "order", "inputs", "harness", "no_saving", "apart"} {
		if declared, ok := a.raw[field]; ok {
			a.report.echo(a.result.at(field), declared)
		}
	}
	a.report.text(a.result.at("evidence"), a.spec.Source.Evidence)
	a.report.echo(a.result.at("metric_specs"), a.raw["metrics"])
	if a.result.has("first_part") || a.spec.Source.FirstPart {
		a.report.flag(a.result.at("first_part"), a.spec.Source.FirstPart)
	}
	if a.smallest() != 0 {
		a.report.number(a.result.at("smallest_change"), a.smallest())
	} else if a.result.has("smallest_change") {
		a.report.differ("smallest_change: the case counts every change")
	}
	if checks, ok := a.raw["answer_checks"]; ok {
		a.report.echo(a.result.at("answer_checks"), checks)
	}
	a.report.skip(a.result.at("made"), "the size of an input that a command makes needs a new run")
	if declared, ok := a.raw["independent_items"]; ok && a.result.has("independent_items") {
		a.report.echo(a.result.at("independent_items"), declared)
	}
	a.publishedArms()
	for i, overhead := range a.result.at("overhead").list() {
		declared, _ := a.raw["overhead"].([]map[string]any)
		if i < len(declared) {
			a.report.text(overhead.at("name"), fmt.Sprint(declared[i]["name"]))
			a.report.text(overhead.at("per"), fmt.Sprint(declared[i]["per"]))
		}
		a.report.skip(overhead.at("tokens"), "the text the tool adds is not published")
	}
}

func (a *auditor) publishedArms() {
	entries := map[string]node{}
	for _, entry := range a.result.at("arms").list() {
		entries[entry.at("name").text()] = entry
	}
	declared, _ := a.raw["arms"].([]map[string]any)
	for i, arm := range a.spec.Arms {
		entry, ok := entries[arm.Name]
		if !ok {
			a.report.differ("arms: %s is not published", arm.Name)
			continue
		}
		delete(entries, arm.Name)
		a.report.echo(entry, declared[i])
		a.arms = append(a.arms, arm)
	}
	for name := range entries {
		a.report.differ("arms: the case does not declare %q", name)
	}
}

func (a *auditor) readItems() error {
	entries := a.result.at("items").list()
	if len(entries) != a.spec.ExpectItems {
		a.report.differ("items: published %d, the case expects %d", len(entries), a.spec.ExpectItems)
	} else {
		a.report.Checked++
	}
	a.everyItemIsPublished(entries)
	for i, entry := range entries {
		read := item{
			id: entry.at("id").text(), group: entry.at("group").text(), values: map[string]map[string]*float64{}, means: map[string]map[string]*float64{},
			kept: map[string]*float64{}, shared: map[string]*float64{}, exit: map[string]*float64{},
		}
		var declared map[string]any
		if i < len(a.spec.Items) {
			declared = a.spec.Items[i]
			a.report.text(entry.at("id"), fmt.Sprint(declared["id"]))
			if group, ok := declared["group"]; ok {
				a.report.text(entry.at("group"), fmt.Sprint(group))
			}
		}
		if family, ok := declared["family"].(string); ok {
			read.family = family
			if entry.has("family") {
				a.report.text(entry.at("family"), family)
			}
		} else if a.spec.Source.Family != "" {
			read.family = entry.at("family").text()
		}
		a.closed = declared["closed_texts"] == true
		texts := map[string][]published{}
		for _, arm := range a.arms {
			for _, session := range entry.at("texts", arm.Name).list() {
				if text := a.publishedText(session); text != nil {
					text.bytes = entry.at("metrics", "bytes", arm.Name).number()
					texts[arm.Name] = append(texts[arm.Name], *text)
				}
			}
			if a.spec.Source.Evidence != "published" && a.sessions == nil && len(texts[arm.Name]) == 0 {
				a.report.differ("%s: no text is published for %s", entry.path, arm.Name)
			}
			read.exit[arm.Name] = entry.at("exit_codes", arm.Name).number()
			if arm.Hook != "" && entry.has("commands") {
				a.report.unchecked("the hook of the tool decides the command")
			} else if entry.has("commands") {
				a.report.text(entry.at("commands", arm.Name), expand(arm.Run, declared))
			}
		}
		a.report.skip(entry.at("exit_codes"), "the exit code of a command needs a new run")
		for _, metric := range a.sizes {
			read.values[metric.Name] = map[string]*float64{}
		}
		read.outcomes, read.outcomeOrder = a.readOutcomes(entry.at("outcomes"))
		a.fromSource(entry, &read)
		if a.sessions == nil {
			a.measureItem(entry, texts, read.values)
		}
		if err := a.countFacts(entry, declared["facts"], texts, &read); err != nil {
			return err
		}
		if err := a.countAnswers(entry, declared["answers"], texts, &read); err != nil {
			return err
		}
		if err := a.judgePromises(entry, declared["facts"], texts, &read); err != nil {
			return err
		}
		a.report.skip(entry.at("outcomes"), fromTable)
		a.items = append(a.items, read)
	}
	a.closed = false
	return nil
}

func expand(command string, fields map[string]any) string {
	for name, value := range fields {
		if text, ok := value.(string); ok {
			command = strings.ReplaceAll(command, "{"+name+"}", text)
		}
	}
	return command
}

func (a *auditor) measureItem(entry node, texts map[string][]published, values map[string]map[string]*float64) {
	for _, metric := range a.sizes {
		for _, arm := range a.arms {
			shown := entry.at("metrics", metric.Name, arm.Name)
			if a.mayFail(entry, arm.Name) {
				a.report.optional(shown, nil)
				continue
			}
			value, reason := a.measureText(metric, texts[arm.Name])
			if reason != "" {
				if len(texts) == 0 {
					reason = fromTable
				}
				values[metric.Name][arm.Name] = shown.number()
				a.report.skip(shown, reason)
				continue
			}
			values[metric.Name][arm.Name] = &value
			a.report.number(shown, value)
		}
	}
}

func (a *auditor) claims() {
	entries := a.result.at("claims").list()
	a.report.verify(len(entries) == len(a.spec.Claims), "claims", fmt.Sprint(len(entries)), fmt.Sprint(len(a.spec.Claims)))
	raw, _ := a.raw["claims"].([]map[string]any)
	for i := range min(len(entries), len(a.spec.Claims)) {
		entry, declared := entries[i], a.spec.Claims[i]
		a.report.echo(entry, raw[i])
		value, ok := a.stats[statKey(declared.Arm, declared.Against, declared.Metric, declared.Stat)]
		if !ok {
			continue
		}
		a.report.number(entry.at("recomputed"), value)
		distance := max(value-declared.Published, declared.Published-value)
		a.report.flag(entry.at("matches"), distance <= declared.Tolerance+1e-9)
	}
}

func statKey(parts ...string) string {
	return strings.Join(parts, "\x00")
}

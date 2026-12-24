package audit

import (
	"fmt"
	"maps"
	"slices"
	"unicode/utf8"

	"github.com/versatile-sh/ai-tool-bench/recount/internal/facts"
)

type kindOfFact struct {
	name   string
	wanted []facts.Fact
}

func kindsOfFacts(declared any, original string) ([]kindOfFact, error) {
	patterns := map[string]string{}
	switch declared := declared.(type) {
	case string:
		patterns[""] = declared
	case map[string]any:
		for name, pattern := range declared {
			patterns[name] = fmt.Sprint(pattern)
		}
	}
	var kinds []kindOfFact
	for _, name := range slices.Sorted(maps.Keys(patterns)) {
		wanted, err := facts.Wanted(patterns[name], original)
		if err != nil {
			return nil, err
		}
		kinds = append(kinds, kindOfFact{name, wanted})
	}
	return kinds, nil
}

func together(kinds []kindOfFact) []facts.Fact {
	var all []facts.Fact
	for _, kind := range kinds {
		all = append(all, kind.wanted...)
	}
	return all
}

func (a *auditor) countFacts(entry node, declared any, texts map[string][]published, read *item) error {
	if declared == nil {
		return nil
	}
	shown, original := entry.at("facts"), texts[a.baseline()]
	read.wanted = shown.at("wanted").number()
	for _, arm := range a.arms {
		read.kept[arm.Name] = shown.at(arm.Name).number()
	}
	for _, pair := range a.spec.Comparisons {
		read.shared[pair.name()] = entry.at("facts_shared", "all", pair.name()).number()
	}
	if len(original) != 1 || original[0].cut {
		reason := cutShort
		if len(original) != 1 {
			reason = "the documents do not say how the facts of several sessions add up"
		} else {
			reason = original[0].whyNotAll()
		}
		a.publishedAfterCut(entry, read)
		for _, field := range []string{"facts", "facts_by_kind", "facts_after_cut", "facts_shared"} {
			a.report.skip(entry.at(field), reason)
		}
		return nil
	}
	kinds, err := kindsOfFacts(declared, original[0].content)
	if err != nil {
		return err
	}
	all := together(kinds)
	wanted := float64(len(all))
	read.wanted = &wanted
	a.report.number(shown.at("wanted"), wanted)
	visible := map[string][]bool{}
	for _, arm := range a.arms {
		if len(texts[arm.Name]) != 1 || texts[arm.Name][0].cut {
			a.report.skip(shown.at(arm.Name), notAll)
			continue
		}
		visible[arm.Name] = facts.Visible(all, texts[arm.Name][0].content)
		kept := float64(facts.Count(visible[arm.Name]))
		read.kept[arm.Name] = &kept
		a.report.number(shown.at(arm.Name), kept)
	}
	for name, shared := range a.sharedFacts(entry.at("facts_shared", "all"), visible, notAll) {
		read.shared[name] = &shared
	}
	a.factsByKind(entry.at("facts_by_kind"), kinds, texts)
	a.factsAfterCut(entry, all, texts, read)
	return nil
}

func (a *auditor) publishedAfterCut(entry node, read *item) {
	read.afterCut = map[string]visibleFacts{}
	for _, model := range []string{hostCutMetric, previewMetric} {
		shown := entry.at("facts_after_cut", model)
		counts := visibleFacts{shown.at("wanted").number(), map[string]*float64{}, map[string]*float64{}}
		for _, arm := range a.arms {
			counts.kept[arm.Name] = shown.at(arm.Name).number()
		}
		for _, pair := range a.spec.Comparisons {
			counts.shared[pair.name()] = entry.at("facts_shared", model, pair.name()).number()
		}
		read.afterCut[model] = counts
	}
}

func (a *auditor) sharedFacts(shown node, visible map[string][]bool, reason string) map[string]float64 {
	counts := map[string]float64{}
	for _, pair := range a.spec.Comparisons {
		first, reference := visible[pair.Arm], visible[pair.Against]
		if first == nil || reference == nil {
			a.report.skip(shown.at(pair.name()), reason)
			continue
		}
		count := 0.0
		for i := range first {
			if first[i] && reference[i] {
				count++
			}
		}
		a.report.number(shown.at(pair.name()), count)
		counts[pair.name()] = count
	}
	return counts
}

func (a *auditor) factsByKind(shown node, kinds []kindOfFact, texts map[string][]published) {
	for _, kind := range kinds {
		if kind.name == "" {
			continue
		}
		if !shown.has(kind.name) {
			a.report.differ("%s: the kind %q is not published", shown.path, kind.name)
			continue
		}
		a.report.number(shown.at(kind.name, "wanted"), float64(len(kind.wanted)))
		for _, arm := range a.arms {
			if len(texts[arm.Name]) != 1 || texts[arm.Name][0].cut {
				a.report.skip(shown.at(kind.name, arm.Name), notAll)
				continue
			}
			a.report.number(shown.at(kind.name, arm.Name), float64(facts.Count(facts.Visible(kind.wanted, texts[arm.Name][0].content))))
		}
	}
}

func (a *auditor) factsAfterCut(entry node, all []facts.Fact, texts map[string][]published, read *item) {
	read.afterCut = map[string]visibleFacts{}
	for _, model := range []string{hostCutMetric, previewMetric} {
		if !slices.ContainsFunc(a.sizes, func(metric metricSpec) bool { return metric.Name == model }) {
			continue
		}
		shown := entry.at("facts_after_cut", model)
		wanted := float64(len(all))
		a.report.number(shown.at("wanted"), wanted)
		counts := visibleFacts{&wanted, map[string]*float64{}, map[string]*float64{}}
		for _, pair := range a.spec.Comparisons {
			counts.shared[pair.name()] = entry.at("facts_shared", model, pair.name()).number()
		}
		visible := map[string][]bool{}
		for _, arm := range a.arms {
			if len(texts[arm.Name]) != 1 {
				continue
			}
			if texts[arm.Name][0].withheld {
				counts.kept[arm.Name] = shown.at(arm.Name).number()
				a.report.skip(shown.at(arm.Name), textWithheld)
				continue
			}
			text, limit := texts[arm.Name][0], hostCut
			if model == previewMetric && text.long() {
				limit = preview
			}
			visible[arm.Name] = facts.Visible(all, leading(text.content, limit))
			kept := float64(facts.Count(visible[arm.Name]))
			counts.kept[arm.Name] = &kept
			a.report.number(shown.at(arm.Name), kept)
		}
		for name, shared := range a.sharedFacts(entry.at("facts_shared", model), visible, "the documents do not say how the facts of several sessions add up") {
			counts.shared[name] = &shared
		}
		read.afterCut[model] = counts
	}
}

func (t published) long() bool {
	return t.cut || utf8.RuneCountInString(t.content) > hostCut
}

func (t published) previewed() (string, bool) {
	size := float64(len(t.content))
	if t.cut {
		if t.bytes == nil {
			return "", false
		}
		size = *t.bytes
	}
	return fmt.Sprintf("Output too large (%.1fKB). Full output saved to: %s\n\nPreview (first 2KB):\n%s\n...\n",
		size/1024, savedTo, leading(t.content, preview)), true
}

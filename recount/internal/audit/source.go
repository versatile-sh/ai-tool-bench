package audit

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/versatile-sh/ai-tool-bench/recount/internal/stats"
)

type sourceSpec struct {
	Evidence, File string
	ID             string `toml:"id_field"`
	Arm            string `toml:"arm_field"`
	Group          string `toml:"group_field"`
	Family         string `toml:"family_field"`
	Note           string `toml:"note_field"`
	Run            string `toml:"run_field"`
	FirstPart      bool   `toml:"first_part"`
}

type session map[string]any

func (a *auditor) readSource() error {
	source := a.spec.Source
	if source.File == "" || source.ID == "" || source.Arm == "" || strings.Contains(source.File, ":") {
		return nil
	}
	path := filepath.Join(a.root, "cases", a.spec.ID, source.File)
	content, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		a.report.differ("cases/%s/%s is missing", a.spec.ID, source.File)
		return nil
	}
	if err != nil {
		return err
	}
	var sessions []session
	if err := json.Unmarshal(content, &sessions); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	a.sessions = map[string][]session{}
	for _, one := range sessions {
		id := fmt.Sprint(one[source.ID])
		a.sessions[id] = append(a.sessions[id], one)
	}
	return nil
}

func (a *auditor) everyItemIsPublished(entries []node) {
	var published []string
	for _, entry := range entries {
		published = append(published, entry.at("id").text())
	}
	for id := range a.sessions {
		if !slices.Contains(published, id) {
			a.report.differ("items: the source has %q and the result has not", id)
		}
	}
}

func (a *auditor) fromSource(entry node, read *item) {
	if a.sessions == nil {
		for _, metric := range entry.at("means").keys() {
			for _, arm := range a.arms {
				a.mean(entry.at("means", metric, arm.Name), read, metric, arm.Name, nil)
			}
		}
		return
	}
	id := entry.at("id").text()
	sessions := a.sessions[id]
	if len(sessions) == 0 {
		a.report.differ("%s: the source has no such item", entry.path)
		return
	}
	entry.at("id").seen[entry.at("id").path] = true
	a.report.Checked++
	if field := a.spec.Source.Group; field != "" {
		read.group = fmt.Sprint(sessions[0][field])
		a.report.text(entry.at("group"), read.group)
	}
	if field := a.spec.Source.Family; field != "" {
		read.family = fmt.Sprint(sessions[0][field])
		if entry.has("family") {
			a.report.text(entry.at("family"), read.family)
		}
	}
	if note, _ := sessions[0][a.spec.Source.Note].(string); note != "" || entry.has("note") {
		a.report.text(entry.at("note"), note)
	}
	a.readRuns(entry, read, sessions)
	for _, metric := range a.spec.Metrics {
		if metric.Field == "" {
			continue
		}
		for _, arm := range a.arms {
			if metric.YesNo {
				a.countSessions(entry, read, metric.Name, arm.Name, a.talliesOf(sessions, arm, metric))
				continue
			}
			shown := entry.at("metrics", metric.Name, arm.Name)
			if a.inRuns() {
				read.values[metric.Name][arm.Name] = read.average(metric.Name, arm.Name)
				a.report.optional(shown, read.values[metric.Name][arm.Name])
				continue
			}
			values := a.valuesOf(sessions, arm, metric)
			var value *float64
			if len(values) > 0 {
				median := stats.Median(values)
				value = &median
			}
			read.values[metric.Name][arm.Name] = value
			a.report.optional(shown, value)
			a.mean(entry.at("means", metric.Name, arm.Name), read, metric.Name, arm.Name, values)
		}
	}
}

func (a *auditor) ofArm(sessions []session, arm armSpec) []session {
	key := arm.Key
	if key == "" {
		key = arm.Name
	}
	return slices.DeleteFunc(slices.Clone(sessions), func(one session) bool { return one[a.spec.Source.Arm] != any(key) })
}

func (a *auditor) valuesOf(sessions []session, arm armSpec, metric metricSpec) []float64 {
	var values []float64
	for _, one := range a.ofArm(sessions, arm) {
		if value, ok := one[metric.Field].(float64); ok {
			values = append(values, value)
		}
	}
	return values
}

func (a *auditor) talliesOf(sessions []session, arm armSpec, metric metricSpec) []tally {
	var counts []tally
	for _, one := range a.ofArm(sessions, arm) {
		switch value := one[metric.Field].(type) {
		case bool:
			if value {
				counts = append(counts, tally{1, 1})
			} else {
				counts = append(counts, tally{0, 1})
			}
		case string:
			passed, total, both := strings.Cut(value, "/")
			some, first := strconv.ParseUint(passed, 10, 32)
			all, second := strconv.ParseUint(total, 10, 32)
			if !both || first != nil || second != nil || some > all {
				a.report.differ("%s: %q is no yes, no or count", metric.Field, value)
				continue
			}
			counts = append(counts, tally{float64(some), float64(all)})
		}
	}
	return counts
}

func (a *auditor) countSessions(entry node, read *item, name, arm string, counts []tally) {
	var sum tally
	for _, count := range counts {
		sum.passed += count.passed
		sum.total += count.total
	}
	if sum.total == 0 {
		if entry.at("outcomes", name, arm).value != nil {
			a.report.differ("%s: the source has no such value", entry.at("outcomes", name, arm).path)
		}
		return
	}
	if read.outcomes[name] == nil {
		read.outcomes[name] = map[string]tally{}
	}
	read.outcomes[name][arm] = sum
	a.report.number(entry.at("outcomes", name, arm, "passed"), sum.passed)
	a.report.number(entry.at("outcomes", name, arm, "total"), sum.total)
}

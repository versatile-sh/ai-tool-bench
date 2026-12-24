package engine

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
	"github.com/versatile-sh/ai-tool-bench/internal/stats"
)

func (out *row) fill(arms []result.Arm, spec result.Metric, cells func(result.Arm) []string) error {
	var values result.Ordered[*float64]
	var counts result.Ordered[*result.Count]
	var means result.Ordered[*float64]
	repeated := false
	for _, arm := range arms {
		if spec.YesNo {
			count, err := total(cells(arm))
			if err != nil {
				return fmt.Errorf("%s: %s: %s: %w", out.ID, arm.Name, spec.Name, err)
			}
			counts.Set(arm.Name, count)
			continue
		}
		all := parsed(cells(arm))
		values.Set(arm.Name, middle(all))
		if len(all) > 1 {
			average := stats.Mean(all)
			means.Set(arm.Name, &average)
			repeated = true
		} else {
			means.Set(arm.Name, middle(all))
		}
	}
	if spec.YesNo {
		out.Outcomes.Set(spec.Name, counts)
	} else {
		out.Metrics.Set(spec.Name, values)
		if repeated {
			out.Means.Set(spec.Name, means)
		}
	}
	return nil
}

func parsed(cells []string) []float64 {
	var values []float64
	for _, c := range cells {
		if value := parse(c); value != nil {
			values = append(values, *value)
		}
	}
	return values
}

func middle(values []float64) *float64 {
	if len(values) == 0 {
		return nil
	}
	found := stats.Median(values)
	return &found
}

func total(cells []string) (*result.Count, error) {
	var sum result.Count
	for _, c := range cells {
		one, err := parseCount(strings.TrimSpace(c))
		if err != nil {
			return nil, err
		}
		sum.Passed += one.Passed
		sum.Total += one.Total
	}
	if sum.Total == 0 {
		return nil, nil //nolint:nilnil // nil is the published form of a missing measurement
	}
	return &sum, nil
}

func parseCount(cell string) (result.Count, error) {
	switch cell {
	case "":
		return result.Count{}, nil
	case "true", "1":
		return result.Count{Passed: 1, Total: 1}, nil
	case "false", "0":
		return result.Count{Total: 1}, nil
	}
	passed, of, split := strings.Cut(cell, "/")
	p, err := strconv.Atoi(passed)
	t, err2 := strconv.Atoi(of)
	if !split || err != nil || err2 != nil || p < 0 || p > t {
		return result.Count{}, fmt.Errorf("%q is not a yes or no and not a count such as 4/5", cell)
	}
	return result.Count{Passed: p, Total: t}, nil
}

func parse(cell string) *float64 {
	value, err := strconv.ParseFloat(strings.TrimSpace(cell), 64)
	if err != nil || math.IsNaN(value) || math.IsInf(value, 0) {
		return nil
	}
	return &value
}

type entry map[string]any

type cell struct{ item, arm string }

func (r *Bench) sessions() ([]row, error) {
	entries, err := r.entries()
	if err != nil {
		return nil, err
	}
	var rows []row
	known := map[string]bool{}
	cells := map[cell][]entry{}
	for i, e := range entries {
		item, arm := e.text(r.Source.IDField), e.text(r.Source.ArmField)
		if item == "" || arm == "" {
			return nil, fmt.Errorf("entry %d has no %s or no %s", i+1, r.Source.IDField, r.Source.ArmField)
		}
		if !known[item] {
			known[item] = true
			rows = append(rows, row{Item: result.Item{
				ID: item, Group: e.text(r.Source.GroupField), Family: e.text(r.Source.FamilyField), Note: e.text(r.Source.NoteField),
			}})
		}
		cells[cell{item, arm}] = append(cells[cell{item, arm}], e)
	}
	for i := range rows {
		out := &rows[i]
		for _, spec := range r.Metrics {
			if err := out.fill(r.Arms, spec, func(arm result.Arm) []string {
				var found []string
				for _, e := range cells[cell{out.ID, key(arm)}] {
					found = append(found, e.text(spec.Field))
				}
				return found
			}); err != nil {
				return nil, err
			}
		}
	}
	if r.Source.RunField == "" {
		return rows, nil
	}
	for i := range rows {
		if rows[i].Runs, err = r.runsOf(rows[i].ID, cells); err != nil {
			return nil, err
		}
		r.average(&rows[i].Item)
	}
	return rows, nil
}

func (r *Bench) entries() ([]entry, error) {
	raw, err := r.sourceFile()
	if err != nil {
		return nil, err
	}
	reader := json.NewDecoder(bytes.NewReader(raw))
	reader.UseNumber()
	var entries []entry
	if err := reader.Decode(&entries); err != nil {
		return nil, fmt.Errorf("%s is not a list of sessions: %w", r.Source.File, err)
	}
	if len(entries) == 0 {
		return nil, errors.New("the list of sessions is empty")
	}
	return entries, nil
}

func (e entry) text(field string) string {
	switch value := e[field].(type) {
	case string:
		return value
	case json.Number:
		return value.String()
	case bool:
		return strconv.FormatBool(value)
	default:
		return ""
	}
}

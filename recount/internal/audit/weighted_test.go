package audit

import (
	"encoding/json"
	"maps"
	"testing"
)

const weightedExample = `{"independent": 6, "attempts_pct": 4.0, "price_pct": -19.8, "time_pct": -0.8, "change_pct": -4.7, "ci95_pct": [-14.3, 6.2]}`

func auditWeighted(t *testing.T, published string, change func(*auditor, *shownVerdict)) *Report {
	t.Helper()
	var value any
	if err := json.Unmarshal([]byte(published), &value); err != nil {
		t.Fatal(err)
	}
	a := &auditor{report: newReport("jobs"), raw: map[string]any{"harness": map[string]any{"board": wholeJobs}}}
	a.arms = []armSpec{{Name: "alone", Role: "baseline"}, {Name: "tool", Role: "candidate"}}
	a.spec.Arms = a.arms
	a.sizes = []metricSpec{{Name: "cost"}, {Name: "time waiting for the model in ms"}, {Name: "total time in ms"}}
	a.spec.Metrics = append(a.sizes[:3:3], metricSpec{Name: "right", YesNo: true})
	pair := func(before, after float64) map[string]*float64 {
		return map[string]*float64{"alone": &before, "tool": &after}
	}
	for i, row := range [][4]float64{{9, 9, -20, -10}, {9, 8, -30, 0}, {8, 9, -10, 10}, {9, 9, -40, -20}, {7, 7, 10, 20}, {9, 7, -20, 0}} {
		a.items = append(a.items, item{
			id: "job-" + string(rune('1'+i)), family: string(rune('A' + i)),
			values:   map[string]map[string]*float64{"cost": pair(100, 100+row[2]), "time waiting for the model in ms": pair(100, 100+row[3]), "total time in ms": pair(100, 900)},
			outcomes: map[string]map[string]tally{"right": {"alone": {row[0], 9}, "tool": {row[1], 9}}},
		})
	}
	one := &shownVerdict{arm: "tool", against: "alone", checks: []check{{name: "right", word: notProven}}}
	change(a, one)
	a.weighted(node{value: value, seen: map[string]bool{}}, one)
	return a.report
}

func TestTheWeightedNumber(t *testing.T) {
	same := func(*auditor, *shownVerdict) {}
	if report := auditWeighted(t, weightedExample, same); len(report.Differences) != 0 || report.Checked != 7 {
		t.Errorf("%d checked, %q", report.Checked, report.Differences)
	}
	for _, wrong := range []string{
		`{"independent": 6, "attempts_pct": 4.1, "price_pct": -19.8, "time_pct": -0.8, "change_pct": -4.7, "ci95_pct": [-14.3, 6.2]}`,
		`{"independent": 6, "attempts_pct": 4.0, "price_pct": -19.8, "time_pct": -0.8, "change_pct": -4.7, "ci95_pct": [-14.5, 6.2]}`,
		`{"independent": 6, "attempts_pct": 4.0, "price_pct": -19.8, "time_pct": -0.8, "change_pct": -4.7, "ci95_pct": [-14.3, 6.2], "withheld": "x"}`,
	} {
		if report := auditWeighted(t, wrong, same); len(report.Differences) != 1 {
			t.Errorf("%s: %q", wrong, report.Differences)
		}
	}
}

func TestWhyThereIsNoWeightedNumber(t *testing.T) {
	without := func(field string, arm string) func(*auditor, *shownVerdict) {
		return func(a *auditor, _ *shownVerdict) {
			a.items[2].values = maps.Clone(a.items[2].values)
			delete(a.items[2].values[field], arm)
		}
	}
	for words, change := range map[string]func(*auditor, *shownVerdict){
		"loses quality": func(a *auditor, one *shownVerdict) {
			one.checks = append(one.checks, check{name: "style", word: worse})
			a.sizes = nil
		},
		"a part is missing: quality": func(a *auditor, _ *shownVerdict) { a.spec.Metrics, a.sizes = nil, nil },
		"a part is missing: price":   func(a *auditor, _ *shownVerdict) { a.sizes = nil },
		"a part is missing: time":    func(a *auditor, _ *shownVerdict) { a.sizes = []metricSpec{a.sizes[0], a.sizes[2]} },
		"a part is missing: quality of job-2": func(a *auditor, one *shownVerdict) {
			a.items[1].outcomes["right"]["tool"] = tally{}
			without("cost", "tool")(a, one)
		},
		"a part is missing: price or time of job-3": without("time waiting for the model in ms", "alone"),
	} {
		published := `{"independent": 0, "withheld": "` + words + `"}`
		if report := auditWeighted(t, published, change); len(report.Differences) != 0 || report.Checked != 2 {
			t.Errorf("%s: %d checked, %q", words, report.Checked, report.Differences)
		}
		if report := auditWeighted(t, weightedExample, change); len(report.Differences) == 0 {
			t.Errorf("%s: the number was accepted", words)
		}
	}
	other := func(a *auditor, _ *shownVerdict) { a.raw["harness"] = map[string]any{"board": "Command output"} }
	if report := auditWeighted(t, weightedExample, other); len(report.Differences) != 1 {
		t.Errorf("another board: %q", report.Differences)
	}
}

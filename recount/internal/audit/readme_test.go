package audit

import "testing"

func TestASideInTheReadmeShowsAShareAsAnAverageAndEveryOtherMeasureAsASum(t *testing.T) {
	const stopped = "attacks that are stopped in percent"
	jobs := []float64{100, 100, 90, 95, 85, 100, 80, 75, 100, 100, 91.6667, 0}
	for name, one := range map[string]struct {
		metric metricSpec
		cell   string
		wrong  int
	}{
		"a share":                         {metricSpec{Name: stopped, Field: "stopped_pct"}, stopped + ": 84.72", 0},
		"a share added up":                {metricSpec{Name: stopped, Field: "stopped_pct"}, stopped + ": 1,017", 1},
		"a share with two digits":         {metricSpec{Name: stopped, Field: "stopped_pct"}, stopped + ": 85", 1},
		"a sum above a thousand":          {metricSpec{Name: "requests", Field: "steps"}, "requests: 1,017", 0},
		"all digits of the sum":           {metricSpec{Name: "requests", Field: "steps"}, "requests: 1,016.6667", 0},
		"a sum that is cut":               {metricSpec{Name: "requests", Field: "steps"}, "requests: 1,016", 1},
		"an average where a sum belongs":  {metricSpec{Name: "requests", Field: "steps"}, "requests: 84.72", 1},
		"the field and not the name says": {metricSpec{Name: stopped, Field: "stopped"}, stopped + ": 84.72", 1},
	} {
		plain := armSpec{Name: "plain", Role: "baseline"}
		a := &auditor{spec: caseFile{ID: "skill", Arms: []armSpec{plain}, Source: sourceSpec{Run: "run"}}, arms: []armSpec{plain}, sizes: []metricSpec{one.metric}, report: newReport("skill"), result: parsed(t, `{"standings": []}`)}
		for _, value := range jobs {
			a.items = append(a.items, item{values: map[string]map[string]*float64{one.metric.Name: {"plain": &value}}})
		}
		a.sideRow(readmeTables{"| Skills: [skill](results/skill.md) | plain | not measured | " + one.cell + " | the reference | the reference |\n"}, "plain")
		if len(a.report.Differences) != one.wrong {
			t.Errorf("%s: %q", name, a.report.Differences)
		}
	}
}

package choice

import (
	"cmp"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
	"github.com/versatile-sh/ai-tool-bench/internal/stats"
)

func newest(results []result.Result) string {
	day := ""
	for i := range results {
		day = max(day, results[i].Harness.Date)
	}
	return day
}

func (r *row) right(results []result.Result) *result.Right {
	test := cmp.Or(r.WholeJobs, r.of.ID)
	for of, c := range recorded(results, r.arm) {
		if of == r.of && c.Arm == r.Side && !of.FirstPart {
			test = of.ID
		}
	}
	for of, c := range recorded(results, r.arm) {
		if of.ID != test || of.FirstPart || of == r.of && c.Arm != r.Side {
			continue
		}
		first := stats.FirstCheck(c.Outcomes)
		if first == nil || first.Candidate.Total == 0 || first.Candidate.Total != first.Reference.Total {
			return nil
		}
		return &result.Right{Test: test, With: first.Candidate.Passed, Without: first.Reference.Passed, Of: first.Candidate.Total}
	}
	return nil
}

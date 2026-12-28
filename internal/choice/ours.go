package choice

import (
	"fmt"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
	"github.com/versatile-sh/ai-tool-bench/internal/stats"
)

func stricter(results []result.Result, rows []*row) {
	for _, r := range rows {
		if !r.Ours || r.Reason != result.Proven || !r.asOftenRight(results) {
			continue
		}
		for _, other := range rows {
			same := !other.Ours && other.Reason == result.Proven && other.Function != "" && other.Function == r.Function
			if same && r.isBehind(results, other) {
				break
			}
		}
		if r.Reason == result.Proven && r.Waits != "" {
			r.Reason, r.Why = result.Waiting, "It is our own, and "+map[string]string{
				result.ForARecording: "its plan wants a second recording first, with jobs in which something that is missing could help.",
				result.ForAPerson:    "its plan leaves it to a person, whatever the numbers are.",
			}[r.Waits]
		}
	}
}

func (r *row) asOftenRight(results []result.Result) bool {
	right := r.right(results)
	switch {
	case right == nil:
		r.Reason, r.Why = result.FewerRight, "It is our own, and nobody counted the right answers of as many whole jobs with it as without it."
	case right.With < right.Without:
		r.Reason = result.FewerRight
		r.Why = fmt.Sprintf("It is our own, and of %d whole jobs %d were right with it and %d without it. For a way of our own that is not enough.", right.Of, right.With, right.Without)
	default:
		return true
	}
	return false
}

func (r *row) isBehind(results []result.Result, other *row) bool {
	together := false
	for i := range results {
		if results[i].Function != "" && results[i].Function != r.Function {
			continue
		}
		ours, theirs := changeOf(&results[i], r.arm), changeOf(&results[i], other.arm)
		if ours == nil || theirs == nil {
			continue
		}
		if together = true; *ours > *theirs {
			r.Reason, r.Behind = result.BetterSide, other.Side
			r.Why = fmt.Sprintf("It is our own, and in the test %s %s saves more.", results[i].ID, other.name())
			return true
		}
	}
	if !together {
		r.Reason, r.Behind = result.NotBeside, other.Side
		r.Why = fmt.Sprintf("It is our own, %s is proven for the same task, and no test has both of them.", other.name())
	}
	return !together
}

func changeOf(of *result.Result, way result.Arm) *float64 {
	if of.FirstPart {
		return nil
	}
	for _, arm := range of.Arms {
		if !sameWay(arm, way) {
			continue
		}
		c, _ := compared(*of, arm.Name, baseline(*of))
		if _, read, _ := stats.Deciding(c); read.Effect != nil {
			return &read.GeomeanChangePct
		}
	}
	return nil
}

func (r *row) name() string {
	if r.arm.Tool != nil {
		return r.arm.Tool.Name + " " + r.arm.Tool.Version
	}
	return r.Plain
}

//go:build load

package session

import (
	"cmp"
	"os"
	"strconv"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/sandbox"
)

// TestARightSolutionPassesEveryTime looks for a check that can fail by luck. It runs the check of every coding job of
// STEADY_PLAN STEADY_RUNS times over its reference solution, on OUTSIDE_PROCESSORS.
func TestARightSolutionPassesEveryTime(t *testing.T) {
	t.Parallel()
	runs, err := strconv.Atoi(cmp.Or(os.Getenv("STEADY_RUNS"), "20"))
	if err != nil {
		t.Fatal(err)
	}
	if err := sandbox.Pin(os.Getenv("OUTSIDE_PROCESSORS"), 2); err != nil {
		t.Fatal(err)
	}
	p := sessionPlan(t, cmp.Or(os.Getenv("STEADY_PLAN"), "plan.toml"))
	for _, task := range p.Queue {
		if !task.has("solution.patch") {
			continue
		}
		t.Run(task.ID, func(t *testing.T) {
			t.Parallel()
			for n := range runs {
				t.Run(strconv.Itoa(n+1), func(t *testing.T) {
					got := checkAfter(t, p, task, "solution.patch")
					if bad := failed(got, Works, Careful, Safe); got.Broken != "" || len(bad) > 0 {
						t.Errorf("the reference solution fails %v %s:\n%s", bad, got.Broken, got.Output)
					}
				})
			}
		})
	}
}

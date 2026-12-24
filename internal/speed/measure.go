package speed

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/versatile-sh/bench-engine/port"
	"github.com/versatile-sh/bench-engine/schema"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

// Measure runs one round that is not recorded and then every round of the plan, rotating the order of the arms.
func Measure(ctx context.Context, plan Plan, runner port.Runner) ([]Sample, error) {
	if plan.Rounds < 1 || len(plan.Items) == 0 {
		return nil, errors.New("the plan is empty")
	}
	var out []Sample
	for round := range plan.Rounds + 1 {
		for _, item := range plan.Items {
			for _, arm := range rotate(item.Commands, round) {
				got, err := runner.Run(ctx, port.Request{Argv: []string{"sh", "-c", arm.Value}})
				if err != nil {
					return nil, fmt.Errorf("%s: %s: %w", item.ID, arm.Key, err)
				}
				if round > 0 {
					out = append(out, sample(item, arm.Key, round, got))
				}
			}
		}
	}
	return out, nil
}

func rotate(arms result.Ordered[string], by int) result.Ordered[string] {
	if len(arms) == 0 {
		return nil
	}
	by %= len(arms)
	return append(append(result.Ordered[string]{}, arms[by:]...), arms[:by]...)
}

func sample(item Item, arm string, round int, got schema.Sample) Sample {
	return Sample{
		Item: item.ID, Family: item.Family, Arm: arm, Round: round, WallMs: milliseconds(got.Wall), CPUMs: milliseconds(got.User + got.Sys),
		PeakKiB: got.MaxRSSKiB, Exit: got.Exit,
	}
}

func milliseconds(d time.Duration) float64 {
	return math.Round(float64(d)/float64(time.Microsecond)) / 1000
}

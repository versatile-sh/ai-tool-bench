package engine

import (
	"fmt"
	"math"

	"github.com/versatile-sh/ai-tool-bench/internal/manifest"
	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

const (
	nearlyEqual   = 0.01
	fewestToJudge = 6
)

func (r *Bench) warnings(items []result.Item) []string {
	if r.Source.Evidence == manifest.Executed || len(items) < fewestToJudge {
		return nil
	}
	alike := 0
	for i := range items {
		for j := range items {
			if i != j && items[i].Family == "" && items[j].Family == "" && r.alike(items[i], items[j]) {
				alike++
				break
			}
		}
	}
	if 2*alike < len(items) {
		return nil
	}
	return []string{fmt.Sprintf(
		"%d of %d items have nearly the same reference value as another item on every metric. "+
			"Items that share their data are one piece of evidence, and then every interval here is too narrow.", alike, len(items),
	)}
}

func (r *Bench) alike(a, b result.Item) bool {
	compared := false
	for _, spec := range r.Metrics {
		if spec.YesNo {
			continue
		}
		x, y := original(r, a, spec.Name), original(r, b, spec.Name)
		if x == nil || y == nil || math.Abs(*x-*y) > nearlyEqual*math.Max(math.Abs(*x), math.Abs(*y)) {
			return false
		}
		compared = true
	}
	return compared
}

func original(r *Bench, item result.Item, metric string) *float64 {
	values, _ := item.Metrics.Get(metric)
	value, _ := values.Get(r.Baseline())
	return value
}

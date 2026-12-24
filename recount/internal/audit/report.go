package audit

import (
	"fmt"
	"math"
	"strconv"

	"github.com/versatile-sh/ai-tool-bench/recount/internal/stats"
)

const besideTheMiddle = 1e-9

// Report counts what was compared in one case and lists what did not match.
type Report struct {
	Case               string
	Checked, Unchecked int
	Differences        []string
	Reasons            map[string]int
	Exact              []string
}

func newReport(id string) *Report {
	return &Report{Case: id, Reasons: map[string]int{}}
}

func (r *Report) differ(format string, values ...any) {
	r.Checked++
	r.Differences = append(r.Differences, fmt.Sprintf(format, values...))
}

func (r *Report) verify(ok bool, where, published, recounted string) {
	if ok {
		r.Checked++
		return
	}
	r.differ("%s: published %s, recounted %s", where, published, recounted)
}

func (r *Report) number(n node, recounted float64) {
	n.seen[n.path] = true
	r.verify(sameValue(n.value, recounted), n.path, show(n.value), plain(recounted))
}

func (r *Report) rounded(n node, recounted float64, digits int) float64 {
	agreed := asPublished(n.value, recounted, digits)
	r.number(n, agreed)
	return agreed
}

func asPublished(published any, recounted float64, digits int) float64 {
	near := besideTheMiddle * max(1, math.Abs(recounted))
	for _, value := range []float64{recounted - near, recounted + near} {
		if either := stats.Round(value, digits); sameValue(published, either) {
			return either
		}
	}
	return stats.Round(recounted, digits)
}

func (r *Report) optional(n node, recounted *float64) {
	if recounted != nil {
		r.number(n, *recounted)
		return
	}
	n.seen[n.path] = true
	r.verify(n.value == nil, n.path, fmt.Sprint(n.value), "none")
}

func (r *Report) roundedOrNone(n node, recounted *float64, digits int) {
	if recounted == nil {
		r.optional(n, nil)
		return
	}
	r.rounded(n, *recounted, digits)
}

func (r *Report) flag(n node, recounted bool) {
	n.seen[n.path] = true
	r.verify(n.value == any(recounted), n.path, fmt.Sprint(n.value), fmt.Sprint(recounted))
}

func (r *Report) text(n node, recounted string) {
	n.seen[n.path] = true
	r.verify(n.value == any(recounted), n.path, fmt.Sprintf("%q", fmt.Sprint(n.value)), fmt.Sprintf("%q", recounted))
}

func (r *Report) open(n node, question string, readings ...any) any {
	n.seen[n.path] = true
	first := readings[0]
	agreed, found := true, false
	for _, reading := range readings {
		agreed = agreed && sameValue(first, reading)
		found = found || sameValue(n.value, reading)
	}
	switch {
	case agreed:
		r.verify(found, n.path, show(n.value), show(first))
	case found:
		r.unchecked("the documents leave open " + question)
		return n.value
	default:
		r.differ("%s: published %s, recounted %s or %s", n.path, show(n.value), show(first), show(readings[1]))
	}
	return first
}

func sameValue(a, b any) bool {
	x, isNumber := a.(float64)
	y, alsoNumber := b.(float64)
	if isNumber && alsoNumber {
		return math.Abs(x-y) <= 1e-9*max(1, math.Abs(y))
	}
	return a == b
}

func show(value any) string {
	switch value := value.(type) {
	case float64:
		return plain(value)
	case string:
		return strconv.Quote(value)
	}
	return fmt.Sprint(value)
}

func (r *Report) repeats(n, original node) {
	switch value := n.value.(type) {
	case map[string]any:
		for _, key := range n.keys() {
			r.repeats(n.at(key), original.at(key))
		}
		for _, key := range original.keys() {
			if !n.has(key) {
				r.differ("%s > %s: missing, the case file has it", n.path, key)
			}
		}
	case []any:
		mine, theirs := n.list(), original.list()
		if len(mine) != len(theirs) {
			r.differ("%s: %d entries, the case file has %d", n.path, len(mine), len(theirs))
			return
		}
		for i := range mine {
			r.repeats(mine[i], theirs[i])
		}
	default:
		n.seen[n.path] = true
		r.verify(sameValue(value, original.value), n.path, show(value), show(original.value)+" in the case file")
	}
}

func (r *Report) skip(n node, reason string) {
	for _, leaf := range n.leaves() {
		if !n.seen[leaf.path] {
			n.seen[leaf.path] = true
			r.unchecked(reason)
		}
	}
}

func (r *Report) unchecked(reason string) {
	r.Unchecked++
	r.Reasons[reason]++
}

func (r *Report) echo(n node, declared any) {
	switch value := declared.(type) {
	case map[string]any:
		for key, item := range value {
			r.echo(n.at(key), item)
		}
	case []map[string]any:
		items := n.list()
		r.verify(len(items) == len(value), n.path, fmt.Sprintf("%d entries", len(items)), fmt.Sprintf("%d", len(value)))
		for i := range min(len(items), len(value)) {
			r.echo(items[i], value[i])
		}
	case []any:
		items := n.list()
		r.verify(len(items) == len(value), n.path, fmt.Sprintf("%d entries", len(items)), fmt.Sprintf("%d", len(value)))
		for i := range min(len(items), len(value)) {
			r.echo(items[i], value[i])
		}
	case string:
		r.text(n, value)
	case bool:
		r.flag(n, value)
	case int64:
		r.number(n, float64(value))
	case float64:
		r.number(n, value)
	default:
		r.unchecked("the case file holds a list that is not compared")
	}
}

func plain(value float64) string {
	return strconv.FormatFloat(value, 'f', -1, 64)
}

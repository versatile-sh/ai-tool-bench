package stats

import (
	"slices"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

const (
	with, without = "with ", "without "

	mainCounter, otherCounter = "tokens", "tokens_cl100k"
)

// Settle gives the verdicts of one case their final word: both token counters agree, and the main questions and the
// others are each corrected (Holm). It never looks at other cases, so adding a tool takes no proof away from another.
func Settle(r *result.Result) {
	var first, second []question
	for i := range r.Comparisons {
		c := &r.Comparisons[i]
		if c.Main {
			first = append(first, questions(c)...)
		} else {
			second = append(second, questions(c)...)
		}
	}
	named := slices.ContainsFunc(r.Comparisons, func(c result.Comparison) bool { return c.Main })
	limit := lookLimit(r)
	correct(first, false, limit)
	if named {
		limit = significant
	}
	correct(second, named, limit)
	for i := range r.Comparisons {
		settleRuns(&r.Comparisons[i], r.FirstPart, named)
	}
	for i := range r.Comparisons {
		c := &r.Comparisons[i]
		_, read, _ := Deciding(*c)
		c.State = State(read, c.Outcomes)
		if r.NoSaving != "" {
			c.State = result.NoSavingClaimed
		}
	}
}

// Level is how small the coin test of the deciding metric has to be, so that it counts although every question of its
// family is asked at once. It is 0 when nothing can be proven: a second question of a recording waits for its final size.
func Level(r result.Result, c result.Comparison) float64 {
	if len(c.Metrics) == 0 || c.Metrics[0].Value.Settled == nil {
		return 0
	}
	s, limit := c.Metrics[0].Value.Settled, lookLimit(&r)
	if s.Second {
		limit = significant
	}
	if s.Second && r.FirstPart && inPairs(c) {
		return 0
	}
	return limit / float64(s.Questions)
}

func correct(family []question, second bool, limit float64) {
	chances := make([]float64, len(family))
	for i, q := range family {
		chances[i] = q.p
	}
	for i, corrected := range Holm(chances) {
		family[i].settle(corrected, len(family), second, limit)
	}
}

// Deciding is the deciding metric over the items that also have the first outcome, so that a saving and its quality
// come from the same items; the last value says whether some items had to be left out for that.
func Deciding(c result.Comparison) (metric string, read result.Paired, partial bool) {
	if len(c.Metrics) == 0 {
		return "", result.Paired{Verdict: noData}, false
	}
	metric, read = c.Metrics[0].Key, c.Metrics[0].Value
	if checked, _, split := Parts(c); split {
		return metric, checked, true
	}
	return metric, read, false
}

// Parts are the deciding metric over the items with and without the first outcome, when there are both.
func Parts(c result.Comparison) (checked, unchecked result.Paired, split bool) {
	if len(c.Metrics) == 0 || len(c.Outcomes) == 0 {
		return checked, unchecked, false
	}
	in, found := c.Groups.Get(with + c.Outcomes[0].Key)
	out, others := c.Groups.Get(without + c.Outcomes[0].Key)
	if !found || !others {
		return checked, unchecked, false
	}
	checked, _ = in.Metrics.Get(c.Metrics[0].Key)
	unchecked, _ = out.Metrics.Get(c.Metrics[0].Key)
	return checked, unchecked, true
}

// Chance is the coin test of what the state reads, see Deciding; with two token counters it is the weaker of the two.
// The second value is false when there is no verdict to test, or when the case claims no saving.
func Chance(c result.Comparison) (float64, bool) {
	if c.State == result.NoSavingClaimed {
		return 0, false
	}
	metrics := c.Metrics
	if _, _, split := Parts(c); split {
		checked, _ := c.Groups.Get(with + c.Outcomes[0].Key)
		metrics = checked.Metrics
	}
	q, asked := ask(metrics)
	return q.p, asked
}

type question struct {
	target *result.Paired
	other  string
	p      float64
}

func questions(c *result.Comparison) []question {
	places := []result.Ordered[result.Paired]{c.Metrics}
	if _, _, split := Parts(*c); split {
		for _, part := range []string{with, without} {
			group, _ := c.Groups.Get(part + c.Outcomes[0].Key)
			places = append(places, group.Metrics)
		}
	}
	var asked []question
	for _, metrics := range places {
		if q, ok := ask(metrics); ok {
			asked = append(asked, q)
		}
	}
	return asked
}

func ask(metrics result.Ordered[result.Paired]) (question, bool) {
	if len(metrics) == 0 || metrics[0].Value.Effect == nil || metrics[0].Value.Independent < FewestItems {
		return question{}, false
	}
	first := &metrics[0].Value
	q := question{target: first, p: SignTest(first.Better, first.Worse)}
	if second, counted := metrics.Get(otherCounter); counted && metrics[0].Key == mainCounter {
		q.other = second.Verdict
		if second.Effect != nil {
			q.p = max(q.p, SignTest(second.Better, second.Worse))
		}
	}
	return q, true
}

func (q question) settle(corrected float64, questions int, second bool, limit float64) {
	alone := q.target.Verdict
	if q.target.Settled != nil {
		alone = q.target.Settled.Alone
	}
	settled := result.Settled{Alone: alone, OtherCounter: q.other, Questions: questions, Second: second, CorrectedP: round(corrected, 4)}
	q.target.Verdict = alone
	if alone == improves || alone == worsens {
		switch {
		case q.other != "" && q.other != alone:
			settled.LostTo = result.LostToCounter
		case !below(q.p, limit):
			settled.LostTo = result.LostToLook
		case !below(corrected, limit):
			settled.LostTo = result.LostToQuestions
		}
	}
	if settled.LostTo != "" {
		q.target.Verdict = notProven
	}
	q.target.Settled = &settled
}

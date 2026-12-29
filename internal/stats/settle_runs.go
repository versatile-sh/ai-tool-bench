package stats

import "github.com/versatile-sh/ai-tool-bench/internal/result"

// EachLook is the limit of the coin test for a main question of a recording, whose data are looked at twice.
const EachLook = significant / 2

func inPairs(c result.Comparison) bool { return len(c.Metrics) > 0 && c.Metrics[0].Value.Checks != nil }

func lookLimit(r *result.Result) float64 {
	for _, c := range r.Comparisons {
		if inPairs(c) {
			return EachLook
		}
	}
	return significant
}

func settleRuns(c *result.Comparison, firstPart, named bool) {
	if !inPairs(*c) {
		return
	}
	if firstPart && named && !c.Main {
		wait(&c.Metrics[0].Value)
	}
	var chances []float64
	var amounts []*result.Paired
	var outcomes []*result.Quality
	for i := range c.Metrics[1:] {
		m := &c.Metrics[1+i].Value
		if m.Verdict != result.NotAsked && m.Effect != nil && m.Independent >= FewestItems {
			amounts, chances = append(amounts, m), append(chances, SignTest(m.Better, m.Worse))
		}
	}
	for i := range c.Outcomes {
		if q := &c.Outcomes[i].Value; q.Pairs != nil && q.Pairs.Alone != result.NotAsked {
			outcomes, chances = append(outcomes, q), append(chances, McNemar(q.Pairs.OnlyReference, q.Pairs.OnlyCandidate))
		}
	}
	corrected := Holm(chances)
	for i, m := range amounts {
		question{target: m, p: chances[i]}.settle(corrected[i], len(chances), true, significant)
		if firstPart {
			wait(m)
		}
	}
	for i, q := range outcomes {
		settleQuality(q, corrected[len(amounts)+i], len(chances), firstPart)
	}
}

func wait(m *result.Paired) {
	if m.Verdict == improves || m.Verdict == worsens {
		m.Verdict = notProven
		if m.Settled != nil {
			m.Settled.LostTo = result.LostToFirstPart
		}
	}
}

func settleQuality(q *result.Quality, corrected float64, questions int, firstPart bool) {
	p := q.Pairs
	p.Questions, p.CorrectedP, p.LostTo = questions, round(corrected, 4), ""
	q.Verdict = p.Alone
	switch {
	case p.Alone == result.QualityWorse && !below(McNemar(p.OnlyReference, p.OnlyCandidate), EachLook):
		q.Verdict, p.LostTo = result.QualityNotProven, result.LostToLook
	case p.Alone == result.QualityWorse && !below(corrected, EachLook):
		q.Verdict, p.LostTo = result.QualityNotProven, result.LostToQuestions
	case p.Alone == result.QualityNotProven || p.Alone == result.QualityWorse:
	case firstPart:
		q.Verdict, p.LostTo = result.QualityNotProven, result.LostToFirstPart
	case p.Alone == result.QualityBetter && !below(corrected, significant):
		q.Verdict, p.LostTo = result.QualityHeld, result.LostToQuestions
	}
	if p.AskedLate {
		q.Verdict = result.NotAsked
	}
}

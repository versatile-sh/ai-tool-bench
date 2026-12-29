package audit

import (
	"slices"

	"github.com/versatile-sh/ai-tool-bench/recount/internal/stats"
)

const (
	improves   = "improves"
	worsens    = "worsens"
	worse      = "worse"
	notProven  = "not proven"
	noChange   = "no change"
	tooFew     = "too few to tell"
	noData     = "no data"
	priceOfJob = "cost in dollars"

	significant   = 0.05
	fewestValues  = 6
	secondCounter = "tokens_cl100k"
	unclaimed     = "no-saving-claimed"
)

func judge(summary stats.Summary, side stats.Side, higherIsBetter bool) string {
	if len(summary.Values) < fewestValues {
		return tooFew
	}
	return direct(summary, side, higherIsBetter)
}

func direct(summary stats.Summary, side stats.Side, higherIsBetter bool) string {
	switch {
	case summary.Lower+summary.Higher == 0:
		return noChange
	case side == 0 || !stats.Below(summary.SignTest, significant):
		return notProven
	case (side > 0) == higherIsBetter:
		return improves
	}
	return worsens
}

func possibleVerdicts(summary stats.Summary, higherIsBetter bool) []string {
	return possibleBy(judge, summary, higherIsBetter)
}

func possibleBy(judge func(stats.Summary, stats.Side, bool) string, summary stats.Summary, higherIsBetter bool) []string {
	sides := []stats.Side{0}
	if stats.Below(summary.SignTest, significant) {
		sides = stats.Sides(summary.Values, summary.Edge)
	}
	var verdicts []string
	for _, side := range sides {
		if verdict := judge(summary, side, higherIsBetter); !slices.Contains(verdicts, verdict) {
			verdicts = append(verdicts, verdict)
		}
	}
	return verdicts
}

func settle(possible []string, summary stats.Summary, low, high float64, higherIsBetter bool) string {
	side := stats.Side(0)
	if high < 0 {
		side = -1
	} else if low > 0 {
		side = 1
	}
	if verdict := judge(summary, side, higherIsBetter); slices.Contains(possible, verdict) {
		return verdict
	}
	return possible[0]
}

type survival struct {
	least, most int
}

func withoutOneFamily(summary stats.Summary, verdict string, higherIsBetter bool) survival {
	var same survival
	if len(summary.Values) == 1 {
		return same
	}
	for i := range summary.Values {
		without := func(values []float64) []float64 { return slices.Concat(values[:i], values[i+1:]) }
		possible := possibleBy(direct, summary.Vote(without(summary.Values), without(summary.Votes)), higherIsBetter)
		if slices.Contains(possible, verdict) {
			same.most++
			if len(possible) == 1 {
				same.least++
			}
		}
	}
	return same
}

func finalWord(first string, second *string, corrected float64) string {
	if first == tooFew {
		return tooFew
	}
	if second != nil && *second != first {
		return notProven
	}
	if proven(first) && !stats.Below(corrected, significant) {
		return notProven
	}
	return first
}

func whatWasLostTo(first string, second *string, corrected float64) string {
	if !proven(first) {
		return ""
	}
	if second != nil && *second != first {
		return "the other token counter"
	}
	if !stats.Below(corrected, significant) {
		return "the number of questions"
	}
	return ""
}

func stateOf(saving, quality string) string {
	switch saving {
	case noData:
		return "no-data"
	case noChange:
		return "no-change"
	case notProven:
		return "saving-not-proven"
	case tooFew:
		return "too-few-to-tell"
	case worsens:
		return "costs-more"
	case improves:
		return "saves-quality-" + map[string]string{
			"": "not-measured", held: "held", better: "held", worse: "lost", notProven: "not-proven",
		}[quality]
	}
	return ""
}

func (s *shownVerdict) split() bool {
	return s.with != nil && s.without != nil && s.with.verdict != s.without.verdict
}

func (s *shownVerdict) strength() string {
	if len(s.summary.Values) < fewestValues {
		return "not tested"
	}
	if s.solid && !s.split() && s.saving().lostTo == "" {
		return "solid"
	}
	return "fragile"
}

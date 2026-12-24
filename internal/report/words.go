package report

import (
	"fmt"
	"strings"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
	"github.com/versatile-sh/ai-tool-bench/internal/stats"
)

const (
	improves = "improves"
	worsens  = "worsens"
	inMost   = " in most examples"
)

var glossary = fmt.Sprintf(`- **Quality** is how often the job was still done right, or how much of the original information is still there. A saving is good only when quality held.
- **Held** means that a loss of quality of %d points or more is excluded, or that nothing is missing where everything was counted. **Not proven** means that the runs are too few to exclude that loss, even when none of them failed.
- **In most examples** is all that a verdict claims: the tool was better, or worse, more often than luck explains. It is no promise for the average or for a bill, because a few examples can change much more than all others. For that, read the typical change with its interval, the total and the worst item.
- **Typical change** is the geometric mean of the changes, in which every item weighs the same and halving and doubling cancel out: -20%% means that a typical item became one fifth smaller.
- **95%% interval** is the range in which the typical change stays in 95 of 100 new random draws of the same items: a wide range means an unsure answer.
- **Too few to tell** means fewer than %d independent items: even if all of them got better, luck alone does that too often. Items that resemble each other, such as three searches in the same project, count as one.
- **Solid** means that the answer about the saving stayed the same when any single item was removed, when the random draws changed, when a second test was used, when a second token counter was used and when all questions of the test were asked at once, and that the items with a quality check give the same answer as the others. A solid "not proven" only means that these data never give a clear answer.
- **Fragile** means that at least one of these attempts changed the answer, so do not rely on it alone.
`, stats.MarginPoints, stats.FewestItems)

func deciding(c result.Comparison) (string, result.Paired) {
	if len(c.Metrics) == 0 {
		return notMeasured, result.Paired{Verdict: noData}
	}
	return c.Metrics[0].Key, c.Metrics[0].Value
}

func apart(c result.Comparison) bool {
	checked, unchecked, split := stats.Parts(c)
	return split && checked.Verdict != unchecked.Verdict
}

func proven(verdict string) bool {
	return verdict == improves || verdict == worsens
}

func said(s result.Paired) string {
	if s.Says != "" {
		return s.Says
	}
	return s.Verdict
}

func kept(q result.Quality) bool {
	return q.Verdict == result.QualityHeld || q.Verdict == result.QualityBetter
}

func hides(f *result.Facts) bool {
	return f != nil && f.Kept < f.Wanted
}

func information(f *result.Facts) string {
	if f == nil {
		return notMeasured
	}
	seen := result.Count{Passed: f.Kept, Total: f.Wanted}
	if f.Wanted == 0 {
		return score(seen)
	}
	share := 100 * float64(f.Kept) / float64(f.Wanted)
	if hides(f) {
		share = min(share, 99.9)
	}
	return fmt.Sprintf("%s (%.1f%%)", score(seen), share)
}

func label(c result.Comparison) string {
	text := saving(c)
	if asked, _ := promises(c); c.State == result.NoSavingClaimed && asked > 0 {
		return text
	}
	if apart(c) {
		text += ", looking only at the items where quality was checked"
	}
	return text
}

func saving(c result.Comparison) string {
	lost := losses(c)
	_, s, _ := stats.Deciding(c)
	saves, costs := "saves", "costs more"
	if s.Says != "" {
		saves, costs = s.Says, s.Says
	}
	saves, costs = saves+inMost, costs+inMost
	switch c.State {
	case result.SavesQualityHeld:
		if doubt := doubts(c); doubt != "" {
			return saves + ", but quality is not proven" + doubt + also(lost)
		} else if lost == "" {
			return saves + ", and quality held"
		}
		return saves + lost
	case result.SavesQualityLost:
		if lost == "" {
			return saves + ", but quality got worse"
		}
		return saves + lost
	case result.SavesQualityNotProven:
		return saves + ", but quality is not proven" + also(lost)
	case result.SavesQualityNotMeasured:
		return saves + ", but quality was not measured" + also(lost)
	case result.SavingNotProven:
		return unproven(s) + lost
	case result.NoChange:
		return "no change" + lost
	case result.CostsMore:
		return costs + also(lost)
	case result.TooFew:
		return fmt.Sprintf("too few to tell: at least %s more independent items needed", count(stats.FewestItems-s.Independent)) + lost
	case result.NoSavingClaimed:
		if asked, _ := promises(c); asked > 0 {
			return keeping(c, lost)
		}
		return said(s) + lost
	case result.NoData:
		return noData + lost
	default:
		return "not judged" + lost
	}
}

func also(lost string) string {
	return strings.ReplaceAll(lost, ", but ", " and ")
}

func keeping(c result.Comparison, lost string) string {
	if _, failed := promises(c); failed == 0 {
		return "every promise was kept" + lost
	}
	return strings.TrimPrefix(lost, ", but ")
}

func unproven(s result.Paired) string {
	what := "saving"
	if s.Settled != nil && s.Settled.Alone == worsens {
		what = "increase"
	}
	switch lostTo(s) {
	case result.LostToCounter:
		return what + " not proven: it depends on the token counter"
	case result.LostToQuestions:
		return fmt.Sprintf("%s not proven: could be luck among %s", what, family(s.Settled))
	default:
		return "saving not proven"
	}
}

func family(s *result.Settled) string {
	if s.Second {
		return count(s.Questions) + " second questions"
	}
	return count(s.Questions) + " questions"
}

func lostTo(s result.Paired) string {
	if s.Settled == nil {
		return ""
	}
	return s.Settled.LostTo
}

func losses(c result.Comparison) string {
	var lost string
	informed, missing := false, false
	for _, o := range c.Outcomes {
		if o.Value.Candidate.Promise {
			continue
		}
		complete := o.Value.CI95Points == nil
		informed = informed || complete
		if o.Value.Verdict != result.QualityWorse {
			continue
		}
		if complete {
			missing = true
		} else {
			lost += ", but quality got worse (" + o.Key + ")"
		}
	}
	if missing || hides(c.Facts) && !informed {
		lost = ", but information is missing" + lost
	}
	lost += broken(c, lost != "")
	if first, others, found := strings.Cut(strings.TrimPrefix(lost, ", but "), ", but "); found {
		return ", but " + first + also(", but "+others)
	}
	return lost
}

func promises(c result.Comparison) (asked, failed int) {
	for _, o := range c.Outcomes {
		if !o.Value.Candidate.Promise {
			continue
		}
		asked++
		if o.Value.Verdict == result.QualityWorse {
			failed++
		}
	}
	return asked, failed
}

func broken(c result.Comparison, more bool) string {
	var all result.Count
	all.Total, all.Passed = promises(c)
	join, verb := ", but ", "were"
	if more {
		join = " and "
	}
	if all.Passed == 1 {
		verb = "was"
	}
	if all.Passed == 0 {
		return ""
	}
	return join + score(all) + " promises " + verb + " broken"
}

func doubts(c result.Comparison) string {
	var unproven []string
	for _, o := range c.Outcomes {
		if !o.Value.Candidate.Promise && o.Value.Verdict == result.QualityNotProven {
			unproven = append(unproven, o.Key)
		}
	}
	if len(unproven) == 0 {
		return ""
	}
	return " (" + strings.Join(unproven, ", ") + ")"
}

func sure(s result.Paired) string {
	if s.CI95Pct == nil || s.Independent < stats.FewestItems {
		return "too few items"
	}
	return span(*s.CI95Pct)
}

func claims(state string) bool {
	switch state {
	case result.SavesQualityHeld, result.SavesQualityLost, result.SavesQualityNotProven, result.SavesQualityNotMeasured, result.CostsMore:
		return true
	default:
		return false
	}
}

func strength(c result.Comparison) string {
	_, s := deciding(c)
	switch {
	case s.Effect == nil || s.Stress == nil:
		return "not tested"
	case s.Stress.Robust && lostTo(s) == "" && !apart(c):
		return "solid"
	default:
		return "fragile"
	}
}

func difference(q result.Quality) string {
	if q.CI95Points == nil {
		return points(q.DifferencePoints) + " points, everything counted"
	}
	return fmt.Sprintf("%s points, 95%% interval %s to %s", points(q.DifferencePoints), points(q.CI95Points[0]), points(q.CI95Points[1]))
}

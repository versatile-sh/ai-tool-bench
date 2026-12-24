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
)

const (
	typicalOfTexts = "the geometric mean of the changes, in which every item weighs the same and halving and doubling cancel out: -20% means that a typical item became one fifth smaller."

	typicalOfRuns = "an average in which every project weighs the same. A job has one number on each side, the average of its runs. We divide the difference of the two numbers by their sum. " +
		"This value lies between -1 and 1, so halving and doubling cancel out, and a job that needed none still counts. " +
		"The mean of these values is written as a percentage: -20% means that a typical job needed one fifth less."

	typicalOfBoth = "an average in which every item weighs the same, and halving and doubling cancel out: -20% means that a typical item became one fifth smaller. " +
		"For texts it is the geometric mean of the changes. For a recording with pairs of runs it is the mean of (with - without) / (with + without), written as a percentage."
)

func words(r result.Result) string {
	if inPairs(r) {
		return glossary(typicalOfRuns)
	}
	return glossary(typicalOfTexts)
}

func glossary(typical string) string {
	return fmt.Sprintf(`- **Quality** is how often the job was still done right, or how much of the original information is still there. A saving is good only when quality held.
- **Held** means that a loss of quality of %d points or more is excluded, or that nothing is missing where everything was counted. **Not proven** means that the runs are too few to exclude that loss, even when none of them failed.
- **In most examples** is all that a verdict claims: the tool was better, or worse, more often than luck explains. When some examples stayed the same, the verdict speaks only about the others and says how many did not change. It is no promise for the average or for a bill, because a few examples can change much more than all others. For that, read the typical change with its interval, the total and the worst item.
- **Typical change** is %s
- **95%% interval** is the range that the data leave open for the typical change. If the whole test were repeated many times with other examples of the same kind, about 95 of 100 such ranges should hold the true change. Where a few examples change far more than the others, it is fewer. A wide range means an unsure answer.
- **Too few to tell** means fewer than %d independent items: even if all of them got better, luck alone does that too often. Items that resemble each other, such as three searches in the same project, count as one.
- **Solid** means that the answer about the saving stayed the same when any single item was removed, when the random draws changed, when a second test was used, when a second token counter was used and when all questions of the test were asked at once, and that the items with a quality check give the same answer as the others. A solid "not proven" only means that these data never give a clear answer.
- **Fragile** means that at least one of these attempts changed the answer, so do not rely on it alone.
`, stats.MarginPoints, typical, stats.FewestItems)
}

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
	switch {
	case s.OnlyTotals != "":
		return fmt.Sprintf("%s: %s (%s of %s jobs have any)", s.Verdict, s.OnlyTotals, count(*s.JobsWithAny), count(s.N))
	case s.Says != "":
		return s.Says
	default:
		return s.Verdict
	}
}

func worded(q result.Quality) string {
	if q.Verdict == result.QualityHeld {
		return q.Verdict + reach(&q)
	}
	return q.Verdict
}

func reach(q *result.Quality) string {
	if q == nil || q.Pairs == nil || q.Pairs.General {
		return ""
	}
	return " on these jobs"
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
	saves, costs = saves+inMost(s), costs+inMost(s)
	switch c.State {
	case result.SavesQualityHeld:
		if doubt := doubts(c); doubt != "" {
			return saves + ", but quality is not proven" + doubt + also(lost)
		} else if lost == "" {
			return saves + ", and quality held" + reach(stats.FirstCheck(c.Outcomes))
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
		if reason := unproven(s); strings.Contains(reason, ", but ") {
			return reason + also(lost)
		}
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
		return s.Verdict + lost
	default:
		return "not judged" + lost
	}
}

func inMost(s result.Paired) string {
	if s.Effect == nil || s.Equal == 0 {
		return " in most examples"
	}
	return " in most of the examples that changed (" + count(s.Equal) + " did not)"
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
	case result.LostToLook:
		return fmt.Sprintf("%s not proven: chance alone does this in %.1f of 100 tries, our limit is %.1f", what, 100*s.SignTestP, 100*stats.EachLook)
	case result.LostToQuestions:
		return fmt.Sprintf("%s not proven: could be luck among %s", what, family(s.Settled))
	case result.LostToFirstPart:
		return what + " not proven: only the first part is recorded"
	}
	went, doubt := "better", ""
	if s.Effect != nil && s.Worse > s.Better {
		went = "worse"
	}
	switch {
	case s.MostOnly:
		doubt = "but the average may not have moved"
	case s.Checks != nil && s.Checks.TookAway != "":
		doubt = "but not when the size of each change counts as well"
	default:
		return what + " not proven"
	}
	if went == "worse" {
		what = "increase"
	}
	return fmt.Sprintf("%s not proven: %s%s, %s", what, went, inMost(s), doubt)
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
		switch {
		case !complete:
			lost += ", but quality got worse (" + o.Key + ")"
		case c.Facts != nil:
			missing = true
		default:
			lost += misses(o)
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

func misses(right result.Entry[result.Quality]) string {
	text := ", but it misses " + count(right.Value.Worse) + " " + right.Key + " that the other side shows"
	if right.Value.Better > 0 {
		text += " and shows " + count(right.Value.Better) + " others"
	}
	return text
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

func hardest(c result.Comparison, q result.Quality) string {
	if q.Pairs == nil || q.Pairs.Pairs == 0 || q.Verdict == result.NotAsked {
		return ""
	}
	worst := q.Pairs.LargestLoss
	if worst == nil {
		return "; no project has fewer right answers than before"
	}
	return fmt.Sprintf("; the largest loss in one project: %s, %s right with %s and %s with %s", worst.Name, score(worst.Reference), c.Against, score(worst.Candidate), c.Arm)
}

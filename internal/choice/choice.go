// Package choice holds the one rule that says when an agent should call a tool, and writes the answers of results/best.json.
package choice

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"iter"
	"slices"
	"strconv"
	"strings"

	"github.com/versatile-sh/ai-tool-bench/internal/manifest"
	"github.com/versatile-sh/ai-tool-bench/internal/result"
	"github.com/versatile-sh/ai-tool-bench/internal/stats"
)

const (
	control     = "control"
	doesNothing = "does-nothing"
	timesOf     = "-speed"
	elapsed     = "time in ms"
	slowCall    = 0.95
	dollars     = "cost in dollars"
	wholeTime   = "total time in ms"
)

type row struct {
	result.Choice
	of      *result.Result
	arm     result.Arm
	chance  float64
	asked   bool
	against result.Comparison
}

// Make judges every tool of every case against the side without a tool, and corrects all questions about single functions together.
func Make(results []result.Result) (result.Best, error) {
	var rows []*row
	for i := range results {
		rows = append(rows, rowsOf(results, &results[i])...)
	}
	var chances []float64
	var asked []*row
	for _, r := range rows {
		if r.asked {
			chances, asked = append(chances, r.chance), append(asked, r)
		}
	}
	for i, corrected := range stats.Holm(chances) {
		asked[i].CorrectedP = &corrected
	}
	for _, r := range rows {
		r.Reason, r.Why = r.judge(results, rows, len(asked))
	}
	stricter(results, rows)
	keepOne(rows)
	out := result.Best{Schema: result.BestSchema, Kind: result.Measured, Recorded: newest(results), Questions: len(asked), Reasons: result.Reasons(), Choices: []result.Choice{}}
	untimed := 0
	for _, r := range rows {
		r.State = result.Off
		switch r.Reason {
		case result.Proven:
			r.State, r.ConfirmedBy = result.On, r.confirmed(rows)
		case result.WithLoss:
			r.State = result.NamedLoss
		}
		for k := range r.Kinds {
			r.Kinds[k].State = kindState(r.Kinds[k], r.State)
		}
		r.Kinds = rounded(r.Kinds)
		r.AddedMs, r.Right = added(results, r.Choice), r.right(results)
		r.CorrectedP = shown(r.CorrectedP)
		if r.AddedMs == nil {
			untimed++
		}
		switch {
		case r.Pasted != "":
			out.Pasted = append(out.Pasted, r.Choice)
		case r.Sentence != "":
			out.Sentences = append(out.Sentences, r.Choice)
		case r.Plain != "":
			out.Plain = append(out.Plain, r.Choice)
		default:
			out.Choices = append(out.Choices, r.Choice)
		}
	}
	if untimed > 0 {
		out.Missing = append(out.Missing, fmt.Sprintf("Time: for %d of %d choices nobody measured yet how much time they add to a call. There added_ms is null, and no choice rests on it.", untimed, len(rows)))
	}
	for _, r := range rows {
		if r.NotCounted != "" {
			out.Missing = append(out.Missing, r.Test+": "+r.NotCounted+" is not in the numbers.")
		}
	}
	hash, err := digest(results)
	out.Version, out.From = hash[:12], "results sha256 "+hash
	return out, err
}

func rowsOf(results []result.Result, of *result.Result) []*row {
	if of.NoSaving != "" {
		return nil
	}
	reference := baseline(*of)
	var rows []*row
	for _, arm := range of.Arms {
		if !wholeJob(arm) && arm.Pasted == "" && (of.Function == "" && (arm.Tool == nil || arm.Tool.Input == "") || arm.Tool == nil && arm.Plain == "") {
			continue
		}
		is := result.Tool{}
		if arm.Tool != nil {
			is = *arm.Tool
		}
		c, _ := compared(*of, arm.Name, reference)
		metric, read, _ := stats.Deciding(c)
		one := &row{of: of, arm: arm, against: c, Choice: result.Choice{
			Test: of.ID, Function: of.Function, Side: arm.Name, Plain: arm.Plain, Sentence: arm.Sentence, Asks: arm.Asks, Pasted: arm.Pasted, Pages: arm.Pages, Ours: arm.Ours, Waits: arm.Waits, Tool: is.Name, ToolVersion: is.Version, Input: is.Input,
			ToolHash: hashOf(*of, is), Families: families(*of), Examples: read.Independent, Against: reference,
			Metric: metric, NotCounted: is.NotCounted, Kinds: kinds(*of, c, metric),
		}}
		if read.Effect != nil {
			one.ChangePct, one.CI95Pct, one.TotalChangePct = &read.GeomeanChangePct, read.CI95Pct, &read.TotalChangePct
		}
		one.chance, one.asked = stats.Chance(c)
		one.asked = one.asked && (of.Function != "" || wholeJob(arm) || arm.Pasted != "")
		if arm.Pasted != "" {
			one.Function = "a pasted text"
		}
		if single, side, found := textOf(results, arm); found {
			one.Function = single.Function + ", pasted"
			if side.Tool != nil {
				one.ToolHash = hashOf(*single, *side.Tool)
			}
		}
		for _, other := range one.simpler(results) {
			beaten, _ := compared(*of, arm.Name, other)
			p, tested := stats.Chance(beaten)
			if one.asked && tested {
				one.chance = max(one.chance, p)
			}
		}
		rows = append(rows, one)
	}
	return rows
}

func (r *row) judge(results []result.Result, rows []*row, questions int) (reason, why string) {
	if r.Function == "" && !wholeJob(r.arm) {
		return result.Mixed, "This test mixes several functions, so it says nothing about a single one."
	}
	switch r.against.State {
	case result.TooFew, result.NoData, "":
		return result.FewExamples, "There are too few examples to tell."
	}
	if r.of.FirstPart && loss(r.against) == "" {
		return result.FirstPart, "To watch: only the " + r.of.Harness.Provisional + ", is recorded, and a part of a recording switches nothing on. " + r.soFar()
	}
	switch r.against.State {
	case result.SavesQualityHeld, result.SavesQualityLost, result.SavesQualityNotProven, result.SavesQualityNotMeasured:
	default:
		return result.NoSaving, "No saving against " + r.Against + " is proven."
	}
	if check, verdict := unsafe(r.against); verdict != "" {
		r.Check = check
		if r.only(rows) && r.accept(results) {
			return result.WithLoss, r.offer()
		}
		return result.NoQuality, "The output is smaller, but " + verdict + "."
	}
	if stress := r.against.Metrics[0].Value.Stress; stress == nil || !stress.Robust {
		return result.Fragile, "One example more or less changes the answer."
	}
	for _, other := range r.simpler(results) {
		if beaten, _ := compared(*r.of, r.Side, other); beaten.State != result.SavesQualityHeld {
			r.Behind = other
			return result.SimplerWay, "It is not proven to be better than the simple way " + other + "."
		}
	}
	if !stats.Survives(*r.CorrectedP) {
		return result.ByLuck, fmt.Sprintf("With %d questions asked at once, this one could be luck.", questions)
	}
	saving := fmt.Sprintf("%.1f%% less than %s in %d independent examples, and nothing is lost", -*r.ChangePct, r.Against, r.Examples)
	var begun string
	r.WholeJobs, begun, r.Check = wholeJobs(results, r.arm)
	switch {
	case r.Check != "":
		return result.LosesJobs, "In whole jobs with Claude it loses (" + r.Check + ")."
	case r.Pasted != "":
		return r.handedOver(results)
	case r.WholeJobs == "":
		return result.Candidate, saving + ". " + needs(r.arm, begun)
	}
	if test, check := unheld(results, r.arm); check != nil {
		r.WholeJobs, r.Check = test, check.Key
		return result.JobsNotHeld, saving + ". " + r.open(check.Value, rows)
	}
	return result.Proven, saving + ". Whole jobs with Claude stayed as good, and show no proven loss in price or time."
}

func (r *row) open(check result.Quality, rows []*row) string {
	why := fmt.Sprintf("But of %d whole jobs with Claude %d were right with it and %d without it, and that does not exclude a loss.", check.Candidate.Total, check.Candidate.Passed, check.Reference.Passed)
	if r.arm.Tool != nil && !r.only(rows) {
		why += " These jobs used " + r.arm.Tool.Name + " for all commands, not only for this one."
	}
	return why
}

func needs(arm result.Arm, begun string) string {
	name := arm.Plain
	if arm.Sentence != "" {
		name = "this sentence"
	}
	if arm.Tool != nil {
		name = arm.Tool.Name + " " + arm.Tool.Version
	}
	if begun != "" {
		return "Missing: complete whole jobs with Claude. " + begun
	}
	return "Missing: a test in which Claude does whole jobs with " + name + "."
}

func (r *row) simpler(results []result.Result) []string {
	if wholeJob(r.arm) {
		return nil
	}
	var names []string
	for _, arm := range r.of.Arms {
		if arm.Role != control || arm.Name == r.Side {
			continue
		}
		c, _ := compared(*r.of, arm.Name, r.Against)
		if arm.Name == doesNothing || c.State == result.SavesQualityHeld && lossless(c) && keepsAll(results, arm) {
			names = append(names, arm.Name)
		}
	}
	return names
}

func lossless(c result.Comparison) bool {
	_, verdict := unsafe(c)
	return verdict == ""
}

func (r *row) confirmed(rows []*row) string {
	for _, other := range rows {
		same := other.Test != r.Test && other.Function == r.Function && other.ToolHash == r.ToolHash && other.Plain == r.Plain && other.Sentence == r.Sentence
		if same && other.Reason == result.Proven && !slices.ContainsFunc(other.Families, func(f string) bool { return slices.Contains(r.Families, f) }) {
			return other.Test
		}
	}
	return ""
}

func unsafe(c result.Comparison) (check, verdict string) {
	checks := 0
	for _, o := range c.Outcomes {
		if o.Value.Candidate.Promise || o.Value.Verdict == result.NotAsked {
			continue
		}
		checks++
		switch o.Value.Verdict {
		case result.QualityWorse:
			return o.Key, "something is lost"
		case result.QualityNotProven:
			return o.Key, "it is not proven that nothing is lost"
		}
	}
	if checks == 0 {
		return "", "nobody checked what is lost"
	}
	return "", ""
}

func keepOne(rows []*row) {
	for _, r := range rows {
		for _, other := range rows {
			if r != other && r.of == other.of && r.arm.Asks == other.arm.Asks && r.Reason == result.Proven && other.Reason == result.Proven && *other.ChangePct < *r.ChangePct {
				r.Reason, r.Behind, r.Why = result.BetterSide, other.Side, "In the same test "+other.Side+" saves more."
			}
		}
	}
}

func wholeJob(arm result.Arm) bool { return arm.Sentence != "" || arm.Asks != "" }

func sameWay(a, b result.Arm) bool {
	if a.Sentence != "" || b.Sentence != "" {
		return a.Sentence == b.Sentence
	}
	if a.Tool == nil || b.Tool == nil {
		return a.Tool == b.Tool && a.Plain != "" && a.Plain == b.Plain
	}
	return a.Tool.Name == b.Tool.Name && a.Tool.Version == b.Tool.Version
}

func wholeJobs(results []result.Result, way result.Arm) (test, begun, lost string) {
	for r, c := range recorded(results, way) {
		if lost := loss(c); lost != "" {
			return r.ID, "", lost
		}
		if way.Pasted == "" && pastes(r, way) {
			begun = "The test " + r.ID + " is about text that a person pastes, and says nothing about the command."
		} else if !r.FirstPart && answers(c) {
			test = r.ID
		} else if r.FirstPart {
			begun = "Of the test " + r.ID + " only the first part is recorded, and it shows no proven loss."
		} else {
			begun = "The test " + r.ID + " lacks a check, a price or a time to judge by."
		}
	}
	return test, begun, ""
}

func unheld(results []result.Result, way result.Arm) (string, *result.Entry[result.Quality]) {
	for r, c := range recorded(results, way) {
		if r.FirstPart || !answers(c) || way.Pasted == "" && pastes(r, way) {
			continue
		}
		first := stats.FirstCheck(c.Outcomes)
		if first.Verdict == result.QualityHeld || first.Verdict == result.QualityBetter {
			continue
		}
		for i := range c.Outcomes {
			if &c.Outcomes[i].Value == first {
				return r.ID, &c.Outcomes[i]
			}
		}
	}
	return "", nil
}

func recorded(results []result.Result, way result.Arm) iter.Seq2[*result.Result, result.Comparison] {
	return func(yield func(*result.Result, result.Comparison) bool) {
		for i := range results {
			r := &results[i]
			if !strings.HasPrefix(strings.ToLower(r.Harness.Model), "claude") || r.Pages != "" && way.Pages != "" && r.Pages != way.Pages {
				continue
			}
			for _, arm := range r.Arms {
				if !sameWay(arm, way) || arm.ToolRuns != nil && arm.ToolRuns.Used == 0 {
					continue
				}
				if c, found := compared(*r, arm.Name, baseline(*r)); found && !yield(r, c) {
					return
				}
			}
		}
	}
}

func answers(c result.Comparison) bool {
	if stats.FirstCheck(c.Outcomes) == nil {
		return false
	}
	if len(c.PerRightResult) == 0 {
		return ranged(c, dollars) && ranged(c, wholeTime)
	}
	price, priced := c.PerRightResult.Get("cost")
	time, timed := c.PerRightResult.Get("time")
	enough := func(p result.PerRight) bool { return p.CI95Pct != nil || stats.Dearer(p) }
	return priced && timed && enough(price) && enough(time)
}

func ranged(c result.Comparison, metric string) bool {
	m, _ := c.Metrics.Get(metric)
	return m.Effect != nil && m.CI95Pct != nil
}

func loss(c result.Comparison) string {
	for _, o := range c.Outcomes {
		if o.Value.Verdict == result.QualityWorse && !o.Value.Candidate.Promise {
			return o.Key
		}
	}
	for _, name := range []string{"cost", "time"} {
		if p, _ := c.PerRightResult.Get(name); stats.Dearer(p) {
			return name + " per right result"
		}
	}
	for _, m := range c.Metrics {
		if (strings.HasPrefix(m.Key, "cost") || strings.HasPrefix(m.Key, "total time") || strings.HasPrefix(m.Key, "latency")) &&
			stats.Said(m.Value.Verdict, "", "worse") != "" {
			return m.Key
		}
	}
	return ""
}

func added(results []result.Result, c result.Choice) *result.Added {
	at := slices.IndexFunc(results, func(r result.Result) bool { return r.ID == c.Test+timesOf })
	if at < 0 {
		return nil
	}
	var more []float64
	for _, item := range results[at].Items {
		times, _ := item.Metrics.Get(elapsed)
		before, _ := times.Get(c.Against)
		after, _ := times.Get(c.Side)
		if before != nil && after != nil {
			more = append(more, *after-*before)
		}
	}
	if len(more) == 0 {
		return nil
	}
	return &result.Added{Median: round(stats.Median(more), 1), P95: round(stats.Percentile(more, slowCall), 1)}
}

func shown(probability *float64) *float64 {
	if probability == nil {
		return nil
	}
	short := round(*probability, 4)
	return &short
}

func round(value float64, decimals int) float64 {
	near, err := strconv.ParseFloat(strconv.FormatFloat(value, 'f', decimals, 64), 64)
	if err != nil {
		return value
	}
	return near
}

func baseline(r result.Result) string {
	for _, arm := range r.Arms {
		if arm.Role == manifest.Baseline {
			return arm.Name
		}
	}
	return ""
}

func compared(r result.Result, arm, against string) (result.Comparison, bool) {
	at := slices.IndexFunc(r.Comparisons, func(c result.Comparison) bool { return c.Arm == arm && c.Against == against })
	if at < 0 {
		return result.Comparison{}, false
	}
	return r.Comparisons[at], true
}

func hashOf(r result.Result, tool result.Tool) string {
	input, _ := r.Inputs.Get(tool.Input)
	if tool.Input == "" {
		return tool.SHA256
	}
	return input.SHA256 + input.Commit
}

func families(r result.Result) []string {
	names := make([]string, 0, len(r.Items))
	for _, item := range r.Items {
		if item.Family == "" {
			names = append(names, item.ID)
		} else {
			names = append(names, item.Family)
		}
	}
	slices.Sort(names)
	return slices.Compact(names)
}

func digest(results []result.Result) (string, error) {
	all := sha256.New()
	for _, r := range results {
		raw, err := result.JSON(r)
		if err != nil {
			return "", err
		}
		fmt.Fprintf(all, "%x  %s\n", sha256.Sum256(raw), r.ID)
	}
	return hex.EncodeToString(all.Sum(nil)), nil
}

package report

import (
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
	"github.com/versatile-sh/ai-tool-bench/internal/stats"
)

const (
	startMark = "<!-- results:start -->"
	endMark   = "<!-- results:end -->"
)

var loaded = regexp.MustCompile(`because a side loaded the library of its job from the internet: (\d+)\.`)

// Index lists the deciding metric of every comparison and checks how many survive Holm over the whole benchmark.
// That check informs and never changes a verdict: otherwise adding a tool could take a proof away from another one.
func Index(results []result.Result) result.Index {
	index := result.Index{Cases: make([]result.IndexCase, 0, len(results))}
	var chances []float64
	var asked []*result.IndexVerdict
	for _, r := range results {
		short := result.IndexCase{
			ID: r.ID, Title: r.Title, Short: r.Short, Note: r.Note, Question: r.Question, NoSaving: r.NoSaving, Evidence: r.Evidence, Order: r.Order, Items: len(r.Items),
			LeftOut: leftOut(r.Limits), Harness: r.Harness, Standings: r.Standings, Verdicts: make([]result.IndexVerdict, 0, len(r.Comparisons)),
		}
		for _, c := range r.Comparisons {
			short.Verdicts = append(short.Verdicts, indexed(r.Arms, c))
			if p, tested := stats.Chance(c); tested {
				chances = append(chances, p)
				asked = append(asked, &short.Verdicts[len(short.Verdicts)-1])
			}
		}
		index.Cases = append(index.Cases, short)
	}
	index.Verdicts = len(chances)
	index.Luck = correct(asked, chances)
	return index
}

func leftOut(limits string) int {
	if found := loaded.FindStringSubmatch(limits); found != nil {
		if rounds, err := strconv.Atoi(found[1]); err == nil {
			return rounds
		}
	}
	return 0
}

func indexed(arms []result.Arm, c result.Comparison) result.IndexVerdict {
	metric, s := deciding(c)
	v := result.IndexVerdict{
		Arm: c.Arm, Against: c.Against, Thesis: c.Thesis, Main: c.Main, Metric: metric, Paired: s, State: c.State,
		Label: label(c), Strength: strength(c), CorrectedP: 1, HoldsAfterCorrection: true, Facts: c.Facts,
	}
	if checked, unchecked, split := stats.Parts(c); split {
		v.Checked, v.Unchecked = &checked, &unchecked
	}
	v.Quality = stats.FirstCheck(c.Outcomes)
	if i := slices.IndexFunc(arms, func(a result.Arm) bool { return a.Name == c.Arm }); i >= 0 {
		if v.Plain, v.ToolRuns = arms[i].Plain, arms[i].ToolRuns; arms[i].Tool != nil {
			v.Tool = arms[i].Tool.Name
		}
	}
	return v
}

func correct(asked []*result.IndexVerdict, chances []float64) result.Luck {
	var luck result.Luck
	var largest float64
	for i, corrected := range stats.Holm(chances) {
		v := asked[i]
		v.CorrectedP = rounded(corrected, 4)
		v.HoldsAfterCorrection = !claims(v.State) || stats.Survives(corrected)
		if !claims(v.State) || v.State == result.CostsMore {
			continue
		}
		luck.Improves++
		largest = max(largest, chances[i])
		if v.HoldsAfterCorrection {
			luck.Survive++
		}
	}
	luck.ExpectedFalse = rounded(min(float64(luck.Improves), float64(len(chances))*largest), 2)
	return luck
}

func rounded(value float64, decimals int) float64 {
	near, err := strconv.ParseFloat(strconv.FormatFloat(value, 'f', decimals, 64), 64)
	if err != nil {
		return value
	}
	return near
}

// Luck is the generated block of the method page: what asking many questions means for the whole benchmark.
func Luck(index result.Index) string {
	return fmt.Sprintf("Over the whole benchmark, %s comparisons were tested and %s claim a saving, with or without quality. "+
		"%s of these also survive when all %s questions are corrected together (Holm). "+
		"At most about %s of the %s are expected to be false (Benjamini and Hochberg).",
		count(index.Verdicts), count(index.Luck.Improves), count(index.Luck.Survive), count(index.Verdicts), expected(index.Luck.ExpectedFalse), count(index.Luck.Improves))
}

func expected(v float64) string {
	if v > 0 && v < 0.1 {
		return "0.1"
	}
	return fmt.Sprintf("%.1f", math.Ceil(10*v)/10)
}

// Summary is the generated block of the README: the answer in one minute, each test and, folded below it, every side and every verdict.
func Summary(index result.Index) string {
	survival := fmt.Sprintf("- **Survives all %d questions** says whether the answer still counts after asking that many questions at once, because with many questions one can look proven by luck. It never changes a verdict, which depends on its own test only.\n", index.Verdicts)
	return minute(index) + answers(index) +
		folded("Every side of every test, quality first", sides(index)) +
		folded("Every verdict, and how well it survives", verdicts(index)) +
		folded("What each word in these tables means", glossary(typicalOfBoth)+survival) +
		Luck(index)
}

func sides(index result.Index) string {
	var rows [][]string
	for _, c := range index.Cases {
		for _, s := range c.Standings {
			metric, change := notMeasured, notMeasured
			if len(s.Scores) > 0 {
				first := s.Scores[0]
				metric = first.Key + ": " + amount(first.Key, first.Value.Total, first.Value.N)
				change = changed(first.Value, s.Role)
				if v := against(c, s); v != nil {
					change += partly(*v)
				}
			}
			rows = append(rows, []string{
				fmt.Sprintf("%s: [%s](results/%s.md)", c.Harness.Board, c.ID, c.ID), s.Arm, qualities(s.Quality), metric, change, sideState(c, s),
			})
		}
	}
	return table([]string{"Test", "Side", "Quality", "Cost or size", "Typical change against the reference", "In plain words"}, rows)
}

func sideState(c result.IndexCase, s result.Standing) string {
	if s.Role == baseline {
		return "the reference"
	}
	if v := against(c, s); v != nil {
		return v.Label
	}
	return "no verdict against the reference"
}

func against(c result.IndexCase, s result.Standing) *result.IndexVerdict {
	for i, v := range c.Verdicts {
		if v.Arm == s.Arm && v.Against == original(c.Standings) {
			return &c.Verdicts[i]
		}
	}
	return nil
}

func original(standings []result.Standing) string {
	for _, s := range standings {
		if s.Role == baseline {
			return s.Arm
		}
	}
	return ""
}

func verdicts(index result.Index) string {
	var rows [][]string
	for _, c := range index.Cases {
		for _, v := range c.Verdicts {
			quality, change, ends, counts := notMeasured, noData, noData, noData
			if v.Quality != nil {
				quality = worded(*v.Quality)
			}
			if v.Effect != nil {
				change, ends, counts = "**"+pct(v.GeomeanChangePct)+"**", sure(v.Paired), split(v.Effect)
			}
			change += partly(v)
			rows = append(rows, []string{
				fmt.Sprintf("[%s](results/%s.md)", c.ID, c.ID), v.Arm + " vs " + v.Against, quality, v.Metric,
				change, ends, counts, "**" + v.Label + "**", v.Strength, survives(v),
			})
		}
	}
	return table([]string{
		"Test", "Comparison", "Quality", "Measure", "Typical change", "95% interval", "Items better / worse / equal",
		"Verdict", "Solid or fragile", fmt.Sprintf("Survives all %d questions", index.Verdicts),
	}, rows)
}

func partly(v result.IndexVerdict) string {
	if v.Checked == nil || v.Checked.Verdict == v.Unchecked.Verdict {
		return ""
	}
	return fmt.Sprintf("; %s where quality was checked, %s elsewhere", change(*v.Checked), change(*v.Unchecked))
}

func change(s result.Paired) string {
	if s.Effect == nil {
		return noData
	}
	return pct(s.GeomeanChangePct)
}

func survives(v result.IndexVerdict) string {
	switch {
	case v.State == result.NoSavingClaimed:
		return "no saving is claimed"
	case !claims(v.State):
		return "nothing was proven"
	case v.HoldsAfterCorrection:
		return "yes"
	default:
		return "**no**"
	}
}

// Splice replaces the generated block of a document, such as the README, and refuses one without exactly one block.
func Splice(document, block string) (string, error) {
	if starts, ends := strings.Count(document, startMark), strings.Count(document, endMark); starts != 1 || ends != 1 {
		return "", fmt.Errorf("the document needs one %s and one %s, found %d and %d", startMark, endMark, starts, ends)
	}
	head, rest, _ := strings.Cut(document, startMark)
	_, tail, found := strings.Cut(rest, endMark)
	if !found {
		return "", fmt.Errorf("in the document %s comes before %s", endMark, startMark)
	}
	return head + startMark + "\n" + block + "\n" + endMark + tail, nil
}

// Terminal is the short form of one case for a terminal.
func Terminal(r result.Result) string {
	var out strings.Builder
	fmt.Fprintf(&out, "%s: %s\n", r.ID, r.Title)
	for _, c := range r.Comparisons {
		metric, s := deciding(c)
		fmt.Fprintf(&out, "  %s vs %s: %s\n", c.Arm, c.Against, label(c))
		if len(c.Outcomes) == 0 {
			fmt.Fprintf(&out, "    quality: %s\n", notMeasured)
		}
		for _, o := range c.Outcomes {
			fmt.Fprintf(&out, "    %s: %s against %s, %s\n", o.Key, score(o.Value.Candidate.Count), score(o.Value.Reference.Count), worded(o.Value))
		}
		if s.Effect != nil {
			fmt.Fprintf(&out, "    %s: %s, interval %s, %s, %s\n", metric, pct(s.GeomeanChangePct), sure(s), said(s), strength(c))
		}
		if apart(c) {
			checked, unchecked, _ := stats.Parts(c)
			fmt.Fprintf(&out, "    %s where quality was checked: %s, %s; elsewhere: %s, %s\n", metric, change(checked), said(checked), change(unchecked), said(unchecked))
		}
	}
	for _, c := range r.Claims {
		if !c.Matches {
			fmt.Fprintf(&out, "  CLAIM DOES NOT MATCH: %s vs %s, %s, %s: published %s, recomputed %s\n",
				c.Arm, c.Against, c.Metric, c.Stat, number(c.Published), number(c.Recomputed))
		}
	}
	return out.String()
}

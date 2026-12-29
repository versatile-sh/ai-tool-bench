package report

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
	"github.com/versatile-sh/ai-tool-bench/internal/stats"
)

const quality = "cheaper in most examples, and quality held on these jobs"

func priceOf(arm, against, state string, change float64) result.IndexVerdict {
	return result.IndexVerdict{
		Arm: arm, Against: against, Metric: price, State: state,
		Paired: result.Paired{
			N: 90, Independent: 11, Checks: &result.RunChecks{Pairs: 90},
			Effect: &result.Effect{GeomeanChangePct: change, CI95Pct: &[2]float64{change - 5, change + 5}},
		},
	}
}

func mainOf(tool, state string, change float64) result.IndexVerdict {
	v := priceOf(tool+"-side", "alone", state, change)
	v.Tool, v.Main = tool, true
	return v
}

func recordedCase(id, short, part string, verdicts ...result.IndexVerdict) result.IndexCase {
	return result.IndexCase{
		ID: id, Title: "The long title of " + id, Short: short, Harness: result.Harness{Model: "a-model", Provisional: part}, Verdicts: verdicts,
		Standings: []result.Standing{{Arm: "alone", Role: baseline}},
	}
}

func everyKind() result.Index {
	held := mainOf("shears", result.SavesQualityHeld, -42)
	held.Label = quality
	plainly := priceOf("no-tags", "alone", result.SavesQualityHeld, -45.7)
	plainly.Label, plainly.Plain = quality, "one line of Perl"
	spoiled := mainOf("axe", result.SavesQualityLost, -30)
	spoiled.Quality = &result.Quality{Verdict: result.QualityWorse}
	other := mainOf("editor", result.NoSavingClaimed, -20.7)
	other.Metric, other.Label = "words left in percent", "not proven"
	words, more := recordedCase("words", "words", "", other), 5.7
	words.Standings = append(words.Standings, result.Standing{
		Arm: "editor-side", Role: "candidate",
		Scores: result.Ordered[result.Score]{{Key: price, Value: result.Score{ChangePct: &more, CI95Pct: &[2]float64{3.8, 7.8}}}},
	})
	single := recordedCase("text", "", "", mainOf("filter", result.SavesQualityHeld, -80))
	single.Harness.Model = noModel
	always, seldom := mainOf("press", result.SavingNotProven, 0.5), mainOf("idler", result.NoChange, 0)
	always.ToolRuns, seldom.ToolRuns = &result.ToolRuns{Used: 65, Of: 65}, &result.ToolRuns{Used: 21, Of: 65}
	return result.Index{Cases: []result.IndexCase{
		single,
		recordedCase("repo", "in a repository", "first part, 65 of 130 pairs", always, seldom, priceOf(idle, "alone", result.SavingNotProven, 2.6)),
		recordedCase("page", "a page", "", held, plainly, priceOf("shears-side", "no-tags", result.CostsMore, 7.3)),
		recordedCase("paste", "a pasted file", "first part, 65 of 130 pairs", mainOf("press", result.SavesQualityNotProven, -24.7)),
		recordedCase("wood", "wood", "", spoiled),
		recordedCase("folder", "a folder", "", mainOf("packer", result.CostsMore, 82.1)),
		words,
	}}
}

func TestTheMinuteNamesEveryWholeJobOnce(t *testing.T) {
	const want = `
- **Cheaper, and quality held on these jobs:** [shears](results/page.md) **-42.0%** (90 pairs). Cheaper still without the tool: one line of Perl, **-45.7%**.
- **Cheaper, but quality is not proven or got worse:** [axe](results/wood.md) **-30.0%** (90 pairs, quality got worse), [press, a pasted file](results/paste.md) **-24.7%** (65 of 130 pairs).
- **Dearer:** [packer](results/folder.md) **+82.1%** (90 pairs).
- **No change in price proven in 2 tests:** [idler](results/repo.md) **0.0%** (65 of 130 pairs, the tool was used in 21), [press, in a repository](results/repo.md) **+0.5%** (65 of 130 pairs).
- **Asked about something else than the price:** [editor](results/words.md), words left, **-20.7%** (90 pairs, not proven), and the price of a job +5.7% (+3.8% to +7.8%).
- **To compare, a tool of ours that does nothing:** [does-nothing](results/repo.md) **+2.6%** (65 of 130 pairs). The data leave open -2.4% to +7.6%.

`
	_, lines, _ := strings.Cut(minute(everyKind()), "no ranking.\n")
	if got, _, _ := strings.Cut(lines, "**Why do most"); got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
	if got := minute(result.Index{Cases: everyKind().Cases[:1]}); got != "" {
		t.Errorf("without a job that a model did there is nothing to say, got %q", got)
	}
}

func TestANoteStandsBesideTheNumberInBothPlaces(t *testing.T) {
	is := recordedCase("page", "a page", "", mainOf("shears", result.SavesQualityHeld, -42))
	is.Note = "short jobs only"
	index := result.Index{Cases: []result.IndexCase{is}}
	if said, want := minute(index), "[shears](results/page.md) **-42.0%** (90 pairs, short jobs only)"; !strings.Contains(said, want) {
		t.Errorf("the first lines have no %q:\n%s", want, said)
	}
	if said, want := answers(index), "| **shears**: [a page](results/page.md), short jobs only |"; !strings.Contains(said, want) {
		t.Errorf("the table has no %q:\n%s", want, said)
	}
}

func TestTheCentsOfANoteAreThoseOfTheRecording(t *testing.T) {
	cents, seen := regexp.MustCompile(`about (\d+) cents`), 0
	for _, c := range published(t).Cases {
		said := cents.FindStringSubmatch(c.Note)
		if said == nil {
			continue
		}
		seen++
		for _, side := range c.Standings {
			spent, _ := side.Scores.Get(price)
			if is := fmt.Sprintf("%.0f", 100*spent.Mean); side.Arm == original(c.Standings) && is != said[1] {
				t.Errorf("%s: a job without the tool costs %s cents, and the note says %s", c.ID, is, said[1])
			}
		}
	}
	if seen == 0 {
		t.Error("no note names a price, so this test proves nothing")
	}
}

func TestAWayWithoutTheToolIsNamedOnlyWhenItDidAsWell(t *testing.T) {
	for name, c := range map[string]struct {
		label, between, want string
	}{
		"the tool costs more":             {quality, result.CostsMore, " Cheaper still without the tool: a sentence, **-9.0%**."},
		"nothing is proven between them":  {quality, result.SavingNotProven, " As cheap without the tool: a sentence, **-9.0%**."},
		"the tool is cheaper":             {quality, result.SavesQualityHeld, ""},
		"its own quality is not proven":   {"cheaper in most examples, but quality is not proven", result.SavingNotProven, ""},
		"nobody compared the two of them": {quality, "", ""},
	} {
		way := priceOf("way", "alone", result.SavesQualityHeld, -9)
		way.Label, way.Plain = c.label, "a sentence"
		verdicts := []result.IndexVerdict{mainOf("press", result.SavesQualityHeld, -10), way}
		if c.between != "" {
			verdicts = append(verdicts, priceOf("press-side", "way", c.between, -1))
		}
		is := recordedCase("a", "a", "", verdicts...)
		if got := (wholeJob{of: is, is: verdicts[0]}).simpler(); got != c.want {
			t.Errorf("%s: got %q want %q", name, got, c.want)
		}
	}
}

func published(t *testing.T) (index result.Index) {
	t.Helper()
	raw, err := os.ReadFile("../../results/index.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &index); err != nil {
		t.Fatal(err)
	}
	return index
}

// Until 24 December, 17:40, the skill unslop stood there with -5.4%, the change of its overused words, and its price had risen by 5.7%.
func TestTheColumnCostHoldsThePriceWhateverTheTestAskedAbout(t *testing.T) {
	index := published(t)
	rows, others := strings.Split(answers(index), "\n"), 0
	for _, c := range index.Cases {
		for _, v := range mainOnes(c) {
			want := beside(c, v, price)
			if !byModel(c) || want == noData {
				continue
			}
			start := fmt.Sprintf("| **%s**: [%s](results/%s.md)", plain(tool(v)), plain(jobsOf(c)), c.ID)
			at := slices.IndexFunc(rows, func(row string) bool {
				return strings.HasPrefix(row, start) && strings.Contains(row, "| "+v.Arm+" vs ")
			})
			if at < 0 {
				t.Errorf("no row for %s in %s", v.Arm, c.ID)
				continue
			}
			cells := strings.Split(rows[at], " | ")
			if got := strings.TrimSuffix(strings.ReplaceAll(cells[3], "**", ""), " (too few items)"); got != want {
				t.Errorf("%s of %s: the column Cost shows %q, and the price changed by %q", v.Arm, c.ID, got, want)
			}
			if v.Metric != price {
				if others++; !strings.HasPrefix(cells[6], "asked about ") {
					t.Errorf("%s of %s: the row does not say what the test asked about: %s", v.Arm, c.ID, cells[6])
				}
			}
		}
	}
	if others == 0 {
		t.Error("no test asks about something else than the price, so this test proves nothing about them")
	}
}

func TestAToolBesideTheMainOneStandsInTheShortAnswerWhateverCameOut(t *testing.T) {
	said := minute(published(t))
	for group, want := range map[string][]string{cheaper: {"[jq, ", "[toon, "}, dearer: {"[serena, ", "[tokensave, "}} {
		_, line, found := strings.Cut(said, "\n- **"+group+":** ")
		line, _, _ = strings.Cut(line, "\n")
		for _, name := range want {
			if !found || strings.Count(line, name) < 2 {
				t.Errorf("%s has to stand under %s for each of its tests:\n%s", name, group, line)
			}
		}
	}
}

func TestTheFrontPageHasAShortNameForEveryWholeJobAndSixLinesAtMost(t *testing.T) {
	index := published(t)
	for _, c := range index.Cases {
		if byModel(c) && c.Short == "" {
			t.Errorf("%s has no short name, so its row would repeat a long title", c.ID)
		}
	}
	said := minute(index)
	if lines := strings.Count(said, "\n- **"); lines == 0 || lines > 6 {
		t.Errorf("%d lines for one minute:\n%s", lines, said)
	}
	for _, j := range wholeJobs(index) {
		if link := "[" + j.name + "](results/" + j.of.ID + ".md)"; strings.Count(said, link) != 1 {
			t.Errorf("%s has to stand there once:\n%s", link, said)
		}
	}
}

func TestTheFrontPageNamesWhatARecordingLeftOut(t *testing.T) {
	const limits = "One agent. Rounds left out on every side, because a side loaded the library of its job from the internet: 9."
	held := verdictOf(12, 0, improves)
	held.Metrics[0].Key = price
	page := Summary(Index([]result.Result{
		{ID: "page", Limits: limits, Harness: result.Harness{Model: "a-model"}, Comparisons: []result.Comparison{held}},
		{ID: "code", Limits: "One agent.", Harness: result.Harness{Model: "a-model"}, Comparisons: []result.Comparison{held}},
	}))
	if got := strings.Count(page, "[9 left out](docs/LIMITS.md#"); got != 2 {
		t.Errorf("the first lines and the table have to say it, and %d places do:\n%s", got, page)
	}
}

func TestNoMarkOfAChartStandsAtAWrongPlace(t *testing.T) {
	open := priceOf("a", "b", "", 40).Paired
	open.CI95Pct = &[2]float64{-10, stats.MostPct}
	for name, all := range map[string][]result.Paired{
		"nothing changed": {{Effect: &result.Effect{}}},
		"small changes":   {priceOf("a", "b", "", -3).Paired, priceOf("a", "b", "", 2).Paired},
		"large changes":   {priceOf("a", "b", "", -42).Paired, priceOf("a", "b", "", 82.1).Paired, priceOf("a", "b", "", 900).Paired},
		"no upper limit":  {open},
	} {
		s := scaleOf(all, 100, 420, allLines)
		if lines := (s.high - s.low) / s.step; lines > allLines+2 || lines != math.Trunc(lines) {
			t.Errorf("%s: %g lines from %g to %g", name, lines, s.low, s.high)
		}
		for _, one := range all {
			ends := []float64{one.GeomeanChangePct}
			if one.CI95Pct != nil {
				ends = append(ends, one.CI95Pct[0])
				if one.CI95Pct[1] < stats.MostPct {
					ends = append(ends, one.CI95Pct[1])
				}
			}
			for _, v := range ends {
				back := s.low + (s.across(v)-s.left)*(s.high-s.low)/(s.right-s.left)
				if v < s.low || v > s.high || math.Abs(back-v) > 0.001 {
					t.Errorf("%s: %g is drawn at %g, on a scale from %g to %g", name, v, back, s.low, s.high)
				}
			}
		}
	}
}

func TestTheFirstChartHasARowForEachPriceAndNoOther(t *testing.T) {
	index := everyKind()
	index.Cases[2].Verdicts[0].Quality = &result.Quality{Candidate: result.Pass{Count: result.Count{Passed: 88, Total: 90}}, Reference: result.Pass{Count: result.Count{Passed: 89, Total: 90}}}
	index.Cases[5].Verdicts[0].Quality = &result.Quality{Candidate: result.Pass{Count: result.Count{Passed: 7, Total: 8}}, Reference: result.Pass{Count: result.Count{Passed: 9, Total: 9}}}
	drawing := MainChart(index)
	for _, want := range []string{
		`>shears <tspan class="m">a page</tspan>`, `>press <tspan class="m">in a repository</tspan>`, ">-42.0%<", ">+82.1%<",
		">88 and 89 of 90<", ">7 of 8 and 9 of 9<",
	} {
		if strings.Count(drawing, want) != 1 {
			t.Errorf("%s stands there %d times", want, strings.Count(drawing, want))
		}
	}
	for _, unwanted := range []string{"editor", "filter", idle} {
		if strings.Contains(drawing, unwanted) {
			t.Errorf("%s is no price of a whole job", unwanted)
		}
	}
	for class, marks := range map[string]int{"b": 1, "o": 2, "u": 1, "n": 2} {
		legend := 1
		if got := strings.Count(drawing, `<circle class="`+class) + strings.Count(drawing, `<rect class="`+class); got != marks+legend {
			t.Errorf("%d marks of the kind %s, want %d and one that explains it", got, class, marks)
		}
	}
}

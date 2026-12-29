// Package report renders results as Markdown, as a chart and as terminal text; the same result gives the same bytes.
package report

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
	"github.com/versatile-sh/ai-tool-bench/internal/stats"
)

type page struct{ strings.Builder }

func (p *page) paragraph(format string, args ...any) {
	fmt.Fprintf(p, format+"\n\n", args...)
}

func (p *page) section(title, body string) {
	fmt.Fprintf(p, "\n## %s\n\n%s", title, body)
}

func (p *page) list(title string, lines []string) {
	p.paragraph("**%s**", title)
	if len(lines) == 0 {
		lines = []string{"none found"}
	}
	p.paragraph("- %s", strings.Join(lines, "\n- "))
}

// Page is the full page of one case: how it is built, quality, savings, verdicts with their proof, every number.
// The evidence maps the name of a published file to its text, to show the exhibits; a missing text becomes a link.
func Page(r result.Result, evidence map[string]string) string {
	p := &page{}
	p.paragraph("# %s", r.Title)
	if r.Harness.Concept != "" {
		p.paragraph("**The idea.** %s", r.Harness.Concept)
	}
	p.paragraph("**Question.** %s", r.Question)
	if r.NoSaving != "" {
		p.paragraph("**This test claims no saving.** %s", r.NoSaving)
	}
	if r.Apart != "" {
		p.paragraph("**This result counts nowhere.** %s", r.Apart)
	}
	p.harness(r)
	p.exhibits(r, evidence)
	p.scoreboard(r)
	p.promises(r, evidence)
	p.paragraph("## How to read the numbers")
	p.WriteString(words(r) + "\n")
	p.paragraph("## Verdicts and their proof")
	named := slices.ContainsFunc(r.Comparisons, func(c result.Comparison) bool { return c.Main })
	if named {
		p.paragraph("**Main questions and second questions.** This case named its main questions before anything was recorded. A false find among them comes in at most 5 of 100 cases like this one. The second questions are corrected apart and have the same limit again, so together the two can come near 10 of 100. A second question never proves what this case set out to prove.")
	}
	for _, c := range r.Comparisons {
		p.dossier(r, c, named)
	}
	p.quality(r)
	p.perRight(r)
	p.weighted(r)
	p.comparisons(r)
	for _, c := range r.Comparisons {
		if len(c.Groups) > 0 {
			p.section(fmt.Sprintf("By group: %s vs %s", c.Arm, c.Against), groupTable(c))
		}
	}
	p.claims(r)
	p.overhead(r)
	p.items(r)
	p.answers(r)
	p.inputs(r)
	return p.String()
}

func (p *page) dossier(r result.Result, c result.Comparison, named bool) {
	metric, s := deciding(c)
	p.paragraph("### %s vs %s", c.Arm, c.Against)
	switch {
	case c.Main:
		p.paragraph("**Main question**, named before the recording.")
	case named:
		p.paragraph("**Second question.**")
	}
	p.paragraph("**Thesis.** %s", c.Thesis)
	p.paragraph("**Verdict: %s.**", label(c))
	if note := use(r, c.Arm); note != "" {
		p.paragraph("**Use of the tool.** %s", note)
	}
	switch {
	case len(c.Outcomes) == 0 && r.NoSaving != "":
		p.paragraph("**Quality.** %s", r.Harness.Quality)
	case len(c.Outcomes) == 0:
		p.paragraph("**Quality first.** Nobody checked whether the job was still done, so no saving here can be called good.")
	default:
		lines := make([]string, len(c.Outcomes))
		for i, o := range c.Outcomes {
			lines[i] = fmt.Sprintf("%s: %s, against %s; difference %s: %s%s", o.Key, passed(o.Value.Candidate), passed(o.Value.Reference), difference(o.Value), worded(o.Value), hardest(c, o.Value))
			if o.Value.Candidate.Promise {
				lines[i] = fmt.Sprintf("promise, %s: kept by %s commands", o.Key, passed(o.Value.Candidate))
			}
		}
		p.list("Quality first", append(lines, wrongs(r, c)...))
	}
	if apart(c) {
		p.parts(c, metric, s)
	}
	switch {
	case s.OnlyTotals != "":
		p.paragraph("**%s:** %s.", metric, said(s))
		return
	case s.Effect == nil:
		p.paragraph("No item has a usable number on both sides, so there is no saving to report.")
		return
	}
	good, bad := evidence(r, c, metric, s)
	p.list("Evidence for the thesis", good)
	p.list("Evidence against it, or that weakens it", bad)
	if s.Stress != nil {
		p.list("Attempts to overturn the answer on "+metric+": "+strength(c), append(attempts(s.Stress), settled(s.Settled)...))
	}
	if s.Independent < stats.FewestItems {
		p.paragraph("**What would give an answer on %s:** at least %d independent items; there are %s.", metric, stats.FewestItems, count(s.Independent))
		return
	}
	p.paragraph("**What would change the answer on %s:** %s.", metric, overturning(r, c, s))
	if !apart(c) && s.Settled != nil {
		p.paragraph("**What this test could have seen on %s:** %s", metric, seeable(r, c, s))
	}
}

func overturning(r result.Result, c result.Comparison, s result.Paired) string {
	limit := "0.05"
	if s.Checks != nil && s.Settled != nil && !s.Settled.Second {
		limit = "0.025"
	}
	switch reason := lostTo(s); {
	case apart(c):
		return "the same answer from the items with and without a quality check"
	case proven(s.Verdict):
		end := s.CI95Pct[0]
		if s.GeomeanChangePct < 0 {
			end = s.CI95Pct[1]
		}
		return fmt.Sprintf("an interval that reaches 0%% (it now ends at %s)", pct(end))
	case reason == result.LostToCounter:
		return "the same answer with both token counters"
	case reason == result.LostToLook:
		return "a coin test below " + limit + " (now " + probability(s.SignTestP) + ")"
	case reason == result.LostToQuestions:
		return "a coin test below " + limit + " after correction for the questions of this test (now " + probability(s.Settled.CorrectedP) + ")"
	case reason == result.LostToFirstPart:
		return "the same answer at the final size of the recording"
	case s.Checks != nil && s.Checks.TookAway != "":
		return "signed ranks below 0.05 (now " + probability(*s.Checks.SignedRankP) + ")"
	case s.MostOnly:
		return "an interval entirely on one side of 0%"
	}
	return "an interval entirely on one side of 0% together with a coin test below " + limit
}

func seeable(r result.Result, c result.Comparison, s result.Paired) string {
	level := stats.Level(r, c)
	asked := family(s.Settled) + " at once"
	if s.Settled.Questions == 1 {
		asked = "one question"
	}
	if s.Checks != nil && !s.Settled.Second {
		asked += " and looks at its data twice"
	}
	switch {
	case level == 0:
		return "nothing yet. A second question of a recording is answered only at its final size."
	case s.VisiblePct == nil && s.Independent < stats.FewestFor(level):
		return fmt.Sprintf("no change, however large. A test that asks %s needs at least %s independent items that all agree, and there are %s.", asked, count(stats.FewestFor(level)), count(s.Independent))
	case s.VisiblePct == nil:
		return "no change, however large, because the results of the items lie too far apart."
	case *s.VisiblePct == 0:
		return "any change at all, because all items gave the same change. The number holds for a test that asks " + asked + "."
	}
	return fmt.Sprintf("a real change of %s or better would be proven in 80 of 100 tests like this one. A smaller one is easy to miss, so \"not proven\" does not say that there is none. The number holds for a test that asks %s.", pct(*s.VisiblePct), asked)
}

func (p *page) parts(c result.Comparison, metric string, all result.Paired) {
	checked, unchecked, _ := stats.Parts(c)
	p.paragraph("**The saving and the quality must come from the same items.** Here the two parts give different answers, so the verdict looks only at the first one.")
	var rows [][]string
	for _, part := range []struct {
		name string
		s    result.Paired
	}{{"Quality was checked", checked}, {"Quality was not checked", unchecked}, {"All together", all}} {
		row := []string{part.name, count(part.s.N), noData, noData, noData, said(part.s)}
		if part.s.Effect != nil {
			row[2], row[3], row[4] = pct(part.s.GeomeanChangePct), sure(part.s), split(part.s.Effect)
		}
		rows = append(rows, row)
	}
	p.WriteString(table([]string{"Items", "How many", metric + ", typical change", "95% interval", "Better / worse / equal", "This number alone"}, rows) + "\n")
}

func perItem(q result.Quality) string {
	return fmt.Sprintf("%s / %s / %s", count(q.Better), count(q.Worse), count(q.Equal))
}

func settled(s *result.Settled) []string {
	if s == nil {
		return nil
	}
	var tried []string
	if s.OtherCounter != "" {
		tried = append(tried, "count tokens with a second counter: "+s.OtherCounter)
	}
	if s.Questions == 1 {
		return tried
	}
	return append(tried, fmt.Sprintf("ask all %s of this test at once: the coin test becomes %s", family(s), probability(s.CorrectedP)))
}

func evidence(r result.Result, c result.Comparison, metric string, s result.Paired) (good, bad []string) {
	add := func(supports bool, format string, args ...any) {
		target := &bad
		if supports {
			target = &good
		}
		*target = append(*target, fmt.Sprintf(format, args...))
	}
	for _, o := range c.Outcomes {
		if o.Value.Verdict != result.NotAsked {
			add(kept(o.Value), "quality, %s: %s", o.Key, worded(o.Value))
		}
	}
	if len(c.Outcomes) == 0 {
		if r.NoSaving == "" {
			add(false, "quality was not measured")
		}
		if c.Facts != nil {
			add(!hides(c.Facts), "information of the original still visible: %s", information(c.Facts))
		}
	}
	if apart(c) {
		add(false, "the answer changes between the items with and without a quality check")
	}
	add(s.Verdict != worsens, "%s: typically %s; 95%% interval: %s", metric, pct(s.GeomeanChangePct), sure(s))
	still, unchanged := "", "did not change at all"
	if r.SmallestChange > 0 {
		still = fmt.Sprintf(" (a change of less than %s%% counts as equal)", strconv.FormatFloat(100*r.SmallestChange, 'f', -1, 64))
		unchanged = "changed by less than that"
	}
	add(s.Better > s.Worse, "better in %s items, worse in %s, equal in %s%s; a fair coin would split %s items at least this unevenly with probability %s",
		count(s.Better), count(s.Worse), count(s.Equal), still, count(s.Better+s.Worse), probability(s.SignTestP))
	if s.Equal > 0 && 4*s.Equal >= s.N {
		add(false, "%s of %s items %s; the median change is %s", count(s.Equal), count(s.N), unchanged, pct(s.MedianChangePct))
	}
	if s.Dropped > 0 {
		add(false, "%s item(s) had no usable number on both sides and were left out", count(s.Dropped))
	}
	if c.ExitCodesPreserved != nil {
		add(*c.ExitCodesPreserved == len(r.Items), "same exit code as the original in %s of %s", count(*c.ExitCodesPreserved), count(len(r.Items)))
	}
	for _, m := range c.Metrics[1:] {
		if m.Value.Effect != nil && m.Value.Verdict != result.NotAsked {
			add(m.Value.Verdict == improves, "%s: %s (%s), %s", m.Key, pct(m.Value.GeomeanChangePct), sure(m.Value), said(m.Value))
		}
	}
	return good, bad
}

func attempts(t *result.Stress) []string {
	agrees := "**disagrees**"
	if t.FlipTestAgrees {
		agrees = "agrees"
	}
	how := "in 10,000 random draws"
	if t.FlipTestExact {
		how = "over every combination"
	}
	return []string{
		fmt.Sprintf("remove any single item: same verdict in %s of %s attempts", count(t.SameWithoutOneItem), count(t.Items)),
		fmt.Sprintf("change the random seed: same verdict in %d of %d attempts", t.SameWithOtherSeeds, t.Seeds),
		fmt.Sprintf("use a second test, which turns the direction of each change at random: a result at least this strong appears with probability %s %s, which %s", probability(t.FlipTestP), how, agrees),
	}
}

func (p *page) quality(r result.Result) {
	var rows [][]string
	how := coinTest
	for _, c := range r.Comparisons {
		for _, o := range c.Outcomes {
			q, coin := o.Value, "everything counted"
			if q.Pairs != nil {
				coin, how = probability(q.Pairs.McNemarP), coinTest+coinOfPairs
			} else if q.SignTestP != nil {
				coin = probability(*q.SignTestP)
			}
			rows = append(rows, []string{
				c.Arm + " vs " + c.Against, o.Key, passed(q.Reference), passed(q.Candidate), difference(q),
				perItem(q), coin, "**" + worded(q) + "**",
			})
		}
	}
	if len(rows) == 0 {
		return
	}
	p.paragraph("## Quality in numbers")
	p.WriteString(table([]string{
		"Comparison", "What was checked", "Right before", "Right after", "Difference", "Better / worse / equal", "Coin test", "Verdict",
	}, rows) + "\n")
	p.paragraph("Before is the side named second in the comparison, after is the side named first. " + how)
}

const (
	coinTest    = "The coin test is the probability that a fair coin splits the items into better and worse at least this unevenly: below 0.05 the split is hard to explain by luck."
	coinOfPairs = " For right answers in a recording, it splits the pairs of sessions in which only one side was right (McNemar)."
)

func (p *page) comparisons(r result.Result) {
	var rows [][]string
	var names []string
	for _, c := range r.Comparisons {
		for _, m := range c.Metrics {
			s, row := m.Value, []string{c.Arm + " vs " + c.Against, m.Key}
			names = append(names, m.Key)
			switch {
			case s.OnlyTotals != "":
				row = append(row, amount(m.Key, s.ReferenceTotal, s.N), amount(m.Key, s.CandidateTotal, s.N), blank, blank, mostlyNone, blank, blank, blank)
			case s.Effect == nil:
				row = append(row, noData, noData, noData, noData, noData, noData, noData, noData)
			default:
				row = append(row, amount(m.Key, s.ReferenceTotal, s.N), amount(m.Key, s.CandidateTotal, s.N), pct(s.TotalChangePct), pct(s.MedianChangePct),
					pct(s.GeomeanChangePct), sure(s), split(s.Effect), probability(s.SignTestP))
			}
			rows = append(rows, append(row, count(s.Dropped), said(s)))
		}
	}
	p.paragraph("## Comparisons")
	p.WriteString(table([]string{
		"Comparison", "Measure", "Total before", "Total after", "Total change", "Median change", "Typical change",
		"95% interval", "Items better / worse / equal", "Coin test", "Items left out", "This number alone",
	}, rows) + "\n")
	p.WriteString("Before is the side named second in the comparison, after is the side named first. " +
		"The total lets a big item weigh more, the median is the item in the middle, the typical change weighs all items the same. " +
		aboutShares(names, "Percentages cannot be added up, so a measure in percent shows the average of the items here and in the tables by group. ") + coinTest +
		" The last column judges this one number and says nothing about quality.\n")
}

func groupTable(c result.Comparison) string {
	var rows [][]string
	checks := checked(c.Groups)
	for _, g := range c.Groups {
		for _, m := range g.Value.Metrics {
			s, row := m.Value, []string{g.Key, m.Key, count(m.Value.N), count(m.Value.Independent)}
			switch {
			case s.OnlyTotals != "":
				row = append(row, amount(m.Key, s.ReferenceTotal, s.N), amount(m.Key, s.CandidateTotal, s.N), blank, mostlyNone, blank)
			case s.Effect == nil:
				row = append(row, noData, noData, noData, noData, noData)
			default:
				row = append(row, amount(m.Key, s.ReferenceTotal, s.N), amount(m.Key, s.CandidateTotal, s.N), pct(s.TotalChangePct), pct(s.GeomeanChangePct), sure(s))
			}
			rows = append(rows, append(append(row, said(s)), qualityOf(g.Value, checks)...))
		}
	}
	if len(checks) == 0 {
		checks = []string{"Information still visible"}
	}
	return table(append([]string{"Group", "Measure", "Items", "Independent", "Total before", "Total after", "Total change", "Typical change", "95% interval", "This number alone"}, checks...), rows)
}

func (p *page) claims(r result.Result) {
	var rows [][]string
	for _, c := range r.Claims {
		matches := "**no**"
		if c.Matches {
			matches = "yes"
		}
		rows = append(rows, []string{
			fmt.Sprintf("%s vs %s, %s, %s", c.Arm, c.Against, c.Metric, c.Stat), number(c.Published), number(c.Recomputed), matches, c.Where,
		})
	}
	if len(rows) > 0 {
		p.section("Published claims, recomputed", table([]string{"Claim", "Published", "Recomputed", "Matches", "Published in"}, rows))
	}
}

func (p *page) overhead(r result.Result) {
	var rows [][]string
	for _, o := range r.Overhead {
		rows = append(rows, []string{o.Name, o.Per, count(o.Tokens)})
	}
	if len(rows) > 0 {
		p.section("Text the tool adds", table([]string{"What", "Added once per", "Tokens"}, rows))
	}
}

func (p *page) items(r result.Result) {
	if len(r.Items) == 0 {
		return
	}
	for _, spec := range r.MetricSpecs {
		if !spec.YesNo && spec.Name != "tokens_cl100k" && spec.Name != "bytes" {
			p.section("Every item: "+spec.Name, itemTable(r, spec.Name))
		}
	}
	for _, name := range r.Items[0].Outcomes.Keys() {
		p.section("Every item: "+name, outcomeTable(r, name))
	}
	var texts bool
	var commands, questions, notes [][]string
	names := r.Items[0].Commands.Keys()
	for _, i := range r.Items {
		texts = texts || len(i.Texts) > 0
		if len(i.Commands) > 0 {
			row := []string{"`" + i.ID + "`"}
			for _, n := range names {
				command, _ := i.Commands.Get(n)
				row = append(row, "<code>"+cell(command)+"</code>")
			}
			commands = append(commands, row)
		}
		if i.Title != "" {
			questions = append(questions, []string{"`" + i.ID + "`", cell(i.Title)})
		}
		if i.Note != "" {
			notes = append(notes, []string{"`" + i.ID + "`", cell(i.Note)})
		}
	}
	if one := oneNumber(r); one != "" {
		p.WriteString("\n" + one + "The typical change comes from these numbers, and the JSON file has every run.\n")
	}
	if texts {
		p.WriteString("\nEach number links to the exact text that was measured, published in full. The JSON file holds its SHA-256.\n")
	}
	if why := reasons(r.Items); len(why) > 0 {
		p.WriteString("\nA number without a link belongs to a text that " + strings.Join(why, ", or that ") + ", so the text is not published. " + whereWithheld(r.ID) + "\n")
	}
	if len(commands) > 0 {
		p.section("Exact commands", table(append([]string{"Item"}, names...), commands))
	}
	if len(questions) > 0 {
		p.section("Questions", table([]string{"Item", "Question"}, questions))
	}
	if len(notes) > 0 {
		p.section("What the source says about an item", table([]string{"Item", "Note"}, notes))
	}
}

func itemTable(r result.Result, metric string) string {
	first, _ := r.Items[0].Metrics.Get(metric)
	names := first.Keys()
	header := append([]string{"Item"}, names...)
	facts := false
	for _, i := range r.Items {
		facts = facts || len(i.Facts) > 0
	}
	if facts {
		for _, n := range names {
			header = append(header, n+": facts")
		}
	}
	rows := make([][]string, 0, len(r.Items))
	for _, i := range r.Items {
		row := []string{"`" + i.ID + "`"}
		values, _ := i.Metrics.Get(metric)
		for _, n := range names {
			row = append(row, measured(r.ID, i, values, n))
		}
		if facts {
			wanted, _ := i.Facts.Get("wanted")
			for _, n := range names {
				kept, _ := i.Facts.Get(n)
				row = append(row, score(result.Count{Passed: kept, Total: wanted}))
			}
		}
		rows = append(rows, row)
	}
	return table(header, rows)
}

func outcomeTable(r result.Result, check string) string {
	first, _ := r.Items[0].Outcomes.Get(check)
	names := first.Keys()
	rows := make([][]string, 0, len(r.Items))
	for _, i := range r.Items {
		row := []string{"`" + i.ID + "`"}
		all, _ := i.Outcomes.Get(check)
		for _, n := range names {
			if right, _ := all.Get(n); right != nil {
				row = append(row, score(*right))
			} else {
				row = append(row, notMeasured)
			}
		}
		rows = append(rows, row)
	}
	return table(append([]string{"Item"}, names...), rows)
}

func measured(id string, i result.Item, values result.Ordered[*float64], arm string) string {
	v, _ := values.Get(arm)
	if v == nil {
		return noData
	}
	if texts, _ := i.Texts.Get(arm); len(texts) > 0 && texts[0].File != "" {
		return fmt.Sprintf("[%s](evidence/%s/%s)", number(*v), id, texts[0].File)
	}
	return number(*v)
}

func reasons(items []result.Item) (why []string) {
	for _, i := range items {
		for _, side := range i.Texts {
			for _, t := range side.Value {
				if t.Withheld != "" && !slices.Contains(why, t.Withheld) {
					why = append(why, t.Withheld)
				}
			}
		}
	}
	return why
}

func withheld(id string, t result.Text) string {
	return "This text " + t.Withheld + ", so it is not published. " + whereWithheld(id)
}

func whereWithheld(id string) string {
	return fmt.Sprintf("Its size and its SHA-256 are in the JSON file, and `go run ./cmd/aibench run %s` writes it to `.cache/withheld/%s/` on your computer.", id, id)
}

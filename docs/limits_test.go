package docs

import (
	"fmt"
	"math"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
	"github.com/versatile-sh/ai-tool-bench/internal/stats"
)

func TestALossInOneProjectCanStillBeHeld(t *testing.T) {
	const projects, runs = 13, 10
	lost := func(wrong int) result.Quality {
		yes, no := true, false
		var all []stats.Judged
		for project := range projects {
			for run := range runs {
				one := stats.Judged{Job: "job", Family: string(rune('a' + project)), Reference: &yes, Candidate: &yes}
				if project == 0 && run < wrong {
					one.Candidate = &no
				}
				all = append(all, one)
			}
		}
		return stats.OutcomeOfPairs(all, stats.MarginPoints)
	}
	if got := lost(4); got.Verdict != result.QualityHeld || got.Pairs.General || got.CI95Points[0] != -9.8 {
		t.Errorf("with 4 of 10 lost in one project the program says %q, general %t, from %v", got.Verdict, got.Pairs.General, got.CI95Points)
	}
	if got := lost(5); got.Verdict == result.QualityHeld {
		t.Errorf("with 5 of 10 lost in one project the program still says %q", got.Verdict)
	}
}

// Some sentences speak of every recording at once. A new recording can make one of them wrong, and nobody would notice.
func TestWhatThePageSaysOfEveryRecordingHoldsForEachOne(t *testing.T) {
	const limits, guide, agents = "docs/LIMITS.md", "docs/RECORD-IT-YOURSELF.md", "AGENTS.md"
	for _, one := range []struct {
		page, says string
		holds      func(recorded) bool
	}{
		{limits, "after a first part, which has half of the planned rounds or less, and when it is complete.", func(r recorded) bool {
			var have, whole int
			_, err := fmt.Sscanf(r.part, "first part, %d of %d pairs", &have, &whole)
			return strings.HasPrefix(r.part, "all") || err == nil && 2*have <= whole
		}},
		{limits, "Every published recording but one used Claude Sonnet 5.6. [The test of the skill `code-review-and-quality`](../results/skill-code-review-and-quality-haiku.md) used Claude Haiku 5.5,", func(r recorded) bool {
			return r.model == map[bool]string{false: "claude-sonnet-5-6", true: "claude-haiku-5-5"}[r.name == reviewTest]
		}},
		{limits, "All whole jobs run in [Claude Code 2.1.357]", func(r recorded) bool { return r.client == "2.1.357 (Claude Code)" }},
		{limits, "at [medium effort](", func(r recorded) bool { return strings.Contains(r.agent, " --effort medium ") }},
		{guide, "All our published recordings used a subscription, which our files call a [licence](", func(r recorded) bool { return r.signIn == "licence" }},
		{guide, "and no published recording has one.", func(r recorded) bool { return r.followed == 0 }},
		{agents, "No result here comes from a job over several sessions, from long work, or from another agent than Claude Code.", func(r recorded) bool {
			return r.followed == 0 && r.longest < time.Hour && strings.HasSuffix(r.client, " (Claude Code)")
		}},
	} {
		if !strings.Contains(text(t, one.page), one.says) {
			t.Errorf("%s no longer says %q, so take it out of this test, too", one.page, one.says)
		}
		for _, r := range everyRecording(t) {
			if !one.holds(r) {
				t.Errorf("%s: %s says %q, and that is not true here: %+v", r.name, one.page, one.says, r)
			}
		}
	}
}

// The history has a row for each recording that is complete now, and says which first parts were never on main. The page counts the others.
func TestThePageCountsTheProofsThatDidNotLast(t *testing.T) {
	proven := map[string]bool{}
	for _, q := range mainQuestions(t) {
		proven[q.recording] = proven[q.recording] || q.Metrics["cost in dollars"].Says != ""
	}
	row := regexp.MustCompile(`the page shows \[the complete recording\]\(\.\./results/([a-z-]+)\.md\)`)
	complete, stayed, gone, unseen := 0, 0, 0, 0
	for line := range strings.Lines(text(t, "docs/CHANGES.md")) {
		one := row.FindStringSubmatch(line)
		if one == nil {
			continue
		}
		stays, went := strings.Contains(line, "was proven before, and it is proven now"), strings.Contains(line, "the complete recording does not prove it")
		switch {
		case strings.Contains(line, "never on `main`"):
			unseen++
		case stays:
			complete, stayed = complete+1, stayed+1
		case went:
			complete, gone = complete+1, gone+1
		default:
			complete++
		}
		if (stays || went) && stays != proven[one[1]] {
			t.Errorf("the history says that the proof of %s stayed: %t, and its page says that the change is proven: %t", one[1], stays, proven[one[1]])
		}
	}
	const says = "eight recordings were published as a first part and are complete now ([the history](CHANGES.md#after-the-first-results) has a row for each). Four of these first parts had proven a change of the price, and one of the four proofs is gone"
	const more = "Four more recordings had a first part that was never on `main`."
	page := text(t, "docs/LIMITS.md")
	if is := fmt.Sprint(complete, stayed+gone, gone, unseen); is != "8 4 1 4" || !strings.Contains(page, says) || !strings.Contains(page, more) {
		t.Errorf("the history has %s published first parts, their proofs, proofs that are gone and first parts that were never on main, and the page has to say %q and %q", is, says, more)
	}
}

func sized(begins string) func(*testing.T) string {
	return func(t *testing.T) string {
		t.Helper()
		n := 0
		for _, one := range everyRecording(t) {
			if !strings.Contains(one.part, "counts nowhere") && strings.HasPrefix(one.part, begins) {
				n++
			}
		}
		return fmt.Sprint(n)
	}
}

func TestEveryWeaknessSaysHowLargeItIsWhatWeDoAndWhatStaysOpen(t *testing.T) {
	parts := strings.Split(text(t, "docs/LIMITS.md"), "\n### ")[1:]
	if len(parts) < 20 {
		t.Fatalf("the page names only %d weaknesses", len(parts))
	}
	for _, part := range parts {
		title, body, _ := strings.Cut(part, "\n")
		body, _, _ = strings.Cut(body, "\n## ")
		at := 0
		for _, label := range []string{"- **How large:** ", "- **What we do:** ", "- **Open:** "} {
			next := strings.Index(body, "\n"+label)
			if next < at || strings.Count(body, "\n"+label) != 1 {
				t.Errorf("%q does not have %q once and in its place", title, label)
			}
			at = next
		}
	}
}

const cacheOfAKey = 5 * time.Minute

func counting(t *testing.T, each func(recorded)) {
	t.Helper()
	for _, one := range everyRecording(t) {
		if !strings.Contains(one.part, "counts nowhere") {
			each(one)
		}
	}
}

func ofRecordings(of func(recorded) int) func(*testing.T) string {
	return func(t *testing.T) string {
		t.Helper()
		n := 0
		counting(t, func(one recorded) { n += of(one) })
		return thousands(int64(n))
	}
}

func TestEverySessionShowsItsAnswerAndItsChangeOrSaysWhyNot(t *testing.T) {
	for _, one := range everyRecording(t) {
		if len(one.silent) > 0 {
			t.Errorf("%s: no answer, or no change and no reason: %v", one.name, one.silent)
		}
	}
}

// The price of the offer is counted on the page, from the average that a quoted command prints. Every other place repeats it.
func TestThePriceOfTheOfferIsTheSameEverywhere(t *testing.T) {
	_, part, _ := strings.Cut(text(t, "docs/LIMITS.md"), "\n### Two tools greet a new user each time\n")
	counted := regexp.MustCompile(` / 1000000 / (\S+) = (\S+%)\n`).FindAllStringSubmatch(part, 2)
	if len(counted) != 2 {
		t.Fatalf("the page counts %d prices of the offer, and not two", len(counted))
	}
	for _, line := range counted {
		if !strings.Contains(part, "\n  "+line[1]+"\n") {
			t.Errorf("the page divides by %s, and no command prints that", line[1])
		}
	}
	says := fmt.Sprintf("about %s of the price of an average session, and at most %s.", counted[0][2], counted[1][2])
	for _, file := range []string{"docs/LIMITS.md", "sessions/case.toml", "cases/agent-sessions/case.toml", "results/agent-sessions.json", "results/agent-sessions.md"} {
		if !strings.Contains(text(t, file), says) {
			t.Errorf("%s does not say %q", file, says)
		}
	}
}

func medianSession(t *testing.T) string {
	t.Helper()
	var all []time.Duration
	counting(t, func(one recorded) { all = append(all, one.took...) })
	slices.Sort(all)
	return fmt.Sprint(int(math.Ceil(all[len(all)/2].Seconds())))
}

func TestTheLongestSessionIsTheOneThatThePageNames(t *testing.T) {
	var longest time.Duration
	counting(t, func(one recorded) { longest = max(longest, one.longest) })
	if says := "The longest one took [" + thousands(longest.Milliseconds()) + "]"; !strings.Contains(text(t, "docs/LIMITS.md"), says) {
		t.Errorf("the page has to say %q", says)
	}
}

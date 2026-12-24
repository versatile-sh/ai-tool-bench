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

// Some sentences of the page speak of every recording at once. A new recording can make one of them wrong, and nobody would notice.
func TestWhatThePageSaysOfEveryRecordingHoldsForEachOne(t *testing.T) {
	page, all := text(t, "docs/LIMITS.md"), everyRecording(t)
	for says, holds := range map[string]func(recorded) bool{
		"are only [a first part](#some-recordings-are-only-a-first-part), half of what we planned or less.": func(r recorded) bool {
			var have, whole int
			_, err := fmt.Sscanf(r.part, "first part, %d of %d pairs", &have, &whole)
			return strings.HasPrefix(r.part, "all") || err == nil && 2*have <= whole
		},
		"Every published recording used Claude Sonnet 5.6.": func(r recorded) bool { return r.model == "claude-sonnet-5-6" },
		"All whole jobs run in [Claude Code 2.1.357]":       func(r recorded) bool { return r.client == "2.1.357 (Claude Code)" },
		"at [medium effort](":                               func(r recorded) bool { return strings.Contains(r.agent, " --effort medium ") },
	} {
		if !strings.Contains(page, says) {
			t.Errorf("the page no longer says %q, so take it out of this test, too", says)
		}
		for _, one := range all {
			if !holds(one) {
				t.Errorf("%s: the page says %q, and that is not true here: %+v", one.name, says, one)
			}
		}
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

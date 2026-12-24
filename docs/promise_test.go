package docs

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
	"github.com/versatile-sh/ai-tool-bench/internal/stats"
)

const (
	unslopPage       = "sessions/skills/unslop/README.md"
	jobsOfUnslop     = 12
	jobsItPromised   = 11
	sessionsOfAPair  = 3
	sessionsOfUnslop = 180
	limitOfTheMain   = 0.025
)

var promised = regexp.MustCompile(`(?s)<!-- table: (promise) -->\n(.*?)\n?<!-- /table -->`)

func promise(t *testing.T) string {
	t.Helper()
	var stored result.Result
	load(t, "results/skill-unslop.json", &stored)
	is := paired(t, "skill-unslop", "unslop", "no-skill", "overused words left in percent")
	return kept(stored.FirstPart, is)
}

func kept(firstPart bool, is result.Paired) string {
	if firstPart {
		return fmt.Sprintf("**First part: %d of %d sessions.** [The result so far](../../../results/skill-unslop.md) has the first wording of each job on every side. It holds no verdict before all %d are there.",
			sessionsOfAPair*is.Checks.Pairs, sessionsOfUnslop, sessionsOfUnslop)
	}
	moved, most := is.Better+is.Worse, max(is.Better, is.Worse)
	counted := fmt.Sprintf("Fewer overused words are left with the skill in %d of the %d jobs, more in %d, and as many in %d. The typical change is %s, with a range from %s to %s. [The whole result](../../../results/skill-unslop.md) has all %d sessions.",
		is.Better, moved+is.Equal, is.Worse, is.Equal, signed(is.GeomeanChangePct), signed(is.CI95Pct[0]), signed(is.CI95Pct[1]), sessionsOfAPair*is.Checks.Pairs)
	switch {
	case is.Verdict != "improves" && is.Verdict != "worsens":
		return "**Not proven.** " + counted
	case most < jobsItPromised:
		return fmt.Sprintf("**Not proven by the rule that this page promised.** %s The program of all tests calls it proven, because it leaves out the jobs that did not move, and %d of %d is enough for it. [This page asked](#what-counts-as-proven) for %d of %d before the first session.",
			counted, most, moved, jobsItPromised, jobsOfUnslop)
	case is.Verdict == "improves":
		return "**Proven: with the skill, fewer overused words are left than with the request alone.** " + counted
	default:
		return "**Proven against the skill: with it, more overused words are left than with the request alone.** " + counted
	}
}

func TestThePromiseOfThePagesAboutSkillsIsKept(t *testing.T) {
	filled(t, []string{unslopPage}, promised, "<!-- table: %s -->\n", "\n<!-- /table -->", map[string]func(*testing.T) string{"promise": promise})
}

func TestAProofWithTooFewJobsIsNoneOnThePageAboutUnslop(t *testing.T) {
	var tooFew []string
	for better := range jobsOfUnslop + 1 {
		for worse := range jobsOfUnslop + 1 - better {
			is := result.Paired{Verdict: "not proven", Effect: &result.Effect{Better: better, Worse: worse, Equal: jobsOfUnslop - better - worse, CI95Pct: &[2]float64{-9, 9}}, Checks: &result.RunChecks{Pairs: 60}}
			if stats.SignTest(better, worse) < limitOfTheMain {
				is.Verdict = "improves"
				if worse > better {
					is.Verdict = "worsens"
				}
			}
			says, enough := kept(false, is), max(better, worse) >= jobsItPromised
			if proven := strings.HasPrefix(says, "**Proven"); proven != enough {
				t.Errorf("%d better and %d worse: the page says %q", better, worse, says)
			}
			if against := strings.HasPrefix(says, "**Proven against"); against != (worse >= jobsItPromised) {
				t.Errorf("%d better and %d worse: the page says %q", better, worse, says)
			}
			if strings.Contains(says, "rule that this page promised") {
				tooFew = append(tooFew, fmt.Sprintf("%d:%d", better, worse))
				if !strings.Contains(says, fmt.Sprintf("%d of %d is enough", max(better, worse), better+worse)) || !strings.Contains(says, "for 11 of 12 before") {
					t.Errorf("%d better and %d worse: the page does not name both numbers: %q", better, worse, says)
				}
			}
		}
	}
	if want := []string{"0:7", "0:8", "0:9", "0:10", "1:9", "1:10", "7:0", "8:0", "9:0", "9:1", "10:0", "10:1"}; !slices.Equal(tooFew, want) {
		t.Errorf("the program is content with fewer jobs at %v, and it should be %v", tooFew, want)
	}
	if says := kept(true, result.Paired{Checks: &result.RunChecks{Pairs: jobsOfUnslop}}); !strings.HasPrefix(says, "**First part: 36 of 180 sessions.**") {
		t.Errorf("the first part is called %q", says)
	}
}

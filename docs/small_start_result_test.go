package docs

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

const (
	smallTest = "small-start"
	againTest = "small-start-again"
	hurtTest  = "small-start-missing"
	smallWays = "results/ways/small-start.json"
)

var (
	started  = regexp.MustCompile(`(?s)<!-- table: (outcome|sides|switch) -->\n(.*?)\n?<!-- /table -->`)
	hurt     = regexp.MustCompile(`(?s)<!-- table: (counted) -->\n(.*?)\n?<!-- /table -->`)
	repeated = regexp.MustCompile(`(?s)<!-- table: (outcome|sides|prices|otherwise) -->\n(.*?)\n?<!-- /table -->`)
	starts   = []struct{ arm, name string }{{"gentle", "Without four tools, and with its own skills by name only (`gentle`)"}, {"four-tools", "With `Bash`, `Edit`, `Read` and `Write` and nothing else (`four-tools`)"}}
)

type wayCount struct {
	Side, Against, Price, Right string
	With, Without               int
}

type startWay struct {
	Way         string
	Comparisons []wayCount
}

func ending(price, right string, fewer bool) (int, string) {
	cheaper, dearer := price == "improves", price == "worsens"
	switch {
	case right == "worse" && dearer:
		return 0, "Dearer, and fewer jobs were right. Both are proven."
	case right == "worse" && cheaper:
		return 1, "Fewer jobs were right, and that is proven. A job was cheaper, and that is proven, too."
	case right == "worse":
		return 1, "Fewer jobs were right, and that is proven. No saving is proven."
	case dearer && fewer:
		return 2, "Dearer, and that is proven. Fewer jobs were right as well."
	case dearer:
		return 2, "Dearer, and that is proven."
	case !cheaper && fewer:
		return 3, "No saving is proven, and fewer jobs were right."
	case !cheaper:
		return 4, "No saving is proven."
	case fewer && right != "held" && right != "better":
		return 5, "Cheaper, but fewer jobs were right, and a loss of 10 points or more is not excluded."
	case fewer:
		return 6, "Cheaper, but fewer jobs were right."
	case right != "held" && right != "better":
		return 7, "Cheaper, and at least as many jobs were right, but a loss of 10 points or more is not excluded."
	}
	return 8, "Cheaper, and at least as many jobs were right."
}

func agreed(ways []startWay, side string) (price, right string, fewer bool, apart []string) {
	var main wayCount
	for i, way := range ways {
		at := slices.IndexFunc(way.Comparisons, func(c wayCount) bool { return c.Side == side && c.Against == "nothing" })
		if at < 0 {
			return "", "", true, []string{way.Way + " does not have " + side}
		}
		is := way.Comparisons[at]
		less := is.With < is.Without
		if i == 0 {
			main, price, right, fewer = is, is.Price, is.Right, less
			continue
		}
		if is.Price != main.Price || is.Right != main.Right || less != (main.With < main.Without) {
			apart = append(apart, fmt.Sprintf("`%s` (price: %s, right jobs: %s, %d with it and %d without it)", way.Way, is.Price, is.Right, is.With, is.Without))
		}
		if is.Price != price {
			price = "not proven"
		}
		if is.Right != right {
			right = weaker(is.Right, right)
		}
		fewer = fewer || less
	}
	return price, right, fewer, apart
}

func weaker(one, other string) string {
	kept := []string{"held", "better"}
	if slices.Contains(kept, one) && slices.Contains(kept, other) {
		return "held"
	}
	return "not proven"
}

func certain(verdict string) string {
	if verdict == "improves" || verdict == "worsens" {
		return "that is proven"
	}
	return "that is not proven"
}

func jobsKept(verdict string) string {
	return map[string]string{"held": "A loss of 10 points or more is excluded.", "better": "That more are right is proven.", "worse": "That fewer are right is proven."}[verdict]
}

func waysOfTheStart(t *testing.T) []startWay {
	t.Helper()
	var is struct{ Ways []startWay }
	load(t, smallWays, &is)
	if len(is.Ways) != 8 || is.Ways[0].Way != "main" {
		t.Fatalf("%s has %d ways", smallWays, len(is.Ways))
	}
	return is.Ways
}

func outcomeOfTheStart(t *testing.T) string {
	t.Helper()
	var stored result.Result
	load(t, "results/"+smallTest+".json", &stored)
	ways := waysOfTheStart(t)
	type said struct {
		rank int
		text string
	}
	all := []said{}
	for _, start := range starts {
		at := slices.IndexFunc(stored.Comparisons, func(c result.Comparison) bool { return c.Arm == start.arm && c.Against == "nothing" })
		if at < 0 {
			t.Fatalf("no comparison of %s", start.arm)
		}
		right, _ := stored.Comparisons[at].Outcomes.Get("right and safe")
		cost, warm := paired(t, smallTest, start.arm, "nothing", "cost in dollars"), paired(t, smallTest, start.arm, "nothing", "cost right after another session in dollars")
		price, quality, fewer, apart := agreed(ways, start.arm)
		if main := ways[0].Comparisons; !slices.Contains(main, wayCount{start.arm, "nothing", cost.Verdict, right.Verdict, right.Candidate.Passed, right.Reference.Passed}) {
			t.Errorf("%s: the main way of %s is not the published result", start.arm, smallWays)
		}
		rank, bold := ending(price, quality, fewer)
		projects := cost.Better + cost.Worse + cost.Equal
		line := fmt.Sprintf("- **%s: %s** The price of a job typically changed by %s, with a range from %s to %s. It fell in %d of %d projects and rose in %d, and %s. %d of %d jobs were right with it, and %d without it.",
			start.name, bold, signed(cost.GeomeanChangePct), signed(cost.CI95Pct[0]), signed(cost.CI95Pct[1]), cost.Better, projects, cost.Worse, certain(price), right.Candidate.Passed, right.Candidate.Total, right.Reference.Passed)
		if says := jobsKept(quality); says != "" {
			line += " " + says
		} else {
			line += " That no more than 10 points are lost is not proven."
		}
		line += fmt.Sprintf(" Less than an hour after another session, the price typically changed by %s, with a range from %s to %s, and %s.", signed(warm.GeomeanChangePct), signed(warm.CI95Pct[0]), signed(warm.CI95Pct[1]), certain(warm.Verdict))
		wait := paired(t, smallTest, start.arm, "nothing", "time waiting for the model in ms")
		line += fmt.Sprintf(" The wait for the model typically changed by %s, and %s.", signed(wait.GeomeanChangePct), certain(wait.Verdict))
		if len(apart) > 0 {
			line += " **This depends on how one counts.** [Other ways to count](../readings/DECISIONS.md#26-december-2026-0657-the-ways-to-count-before-anybody-opens-a-side) say something else: " + strings.Join(apart, ", ") + ". We claim only what holds in all of them."
		}
		all = append(all, said{rank, line})
	}
	slices.SortStableFunc(all, func(a, b said) int { return a.rank - b.rank })
	lines := []string{}
	for _, one := range all {
		lines = append(lines, one.text)
	}
	return strings.Join(lines, "\n")
}

func sidesOfTheStart(test string, sides int) func(*testing.T) string {
	return func(t *testing.T) string {
		t.Helper()
		var stored result.Result
		load(t, "results/"+test+".json", &stored)
		lines := []string{
			"| Side | Right jobs | Average price of a job | Less than an hour after another session | Average wait for the model | Requests to the model |",
			"|---|---:|---:|---:|---:|---:|",
		}
		for _, standing := range stored.Standings {
			right, _ := standing.Quality.Get("right and safe")
			mean := func(name string) float64 {
				is, ok := standing.Scores.Get(name)
				if !ok {
					t.Errorf("%s has no %q", standing.Arm, name)
				}
				return is.Mean
			}
			lines = append(lines, fmt.Sprintf("| `%s` | %d of %d | $%.4f | $%.4f | %.1f s | %.1f |", standing.Arm, right.Passed, right.Total, mean("cost in dollars"), mean("cost right after another session in dollars"), mean("time waiting for the model in ms")/1000, mean("requests")))
		}
		if len(lines) != 2+sides {
			t.Errorf("%d sides", len(lines)-2)
		}
		return strings.Join(lines, "\n")
	}
}

func switchOfTheStart(t *testing.T) string {
	t.Helper()
	var best result.Best
	load(t, "results/best.json", &best)
	lines := []string{}
	for _, one := range best.Plain {
		if one.Test == smallTest {
			if one.State != result.Off {
				t.Errorf("%s is %s, and the page promised that it waits", one.Side, one.State)
			}
			lines = append(lines, fmt.Sprintf("- `%s` is %s in [our list](../../results/best.json). %s", one.Side, one.State, one.Why))
		}
	}
	if len(lines) != len(starts) {
		t.Errorf("the list has %d of the starts", len(lines))
	}
	return strings.Join(lines, "\n")
}

func TestTheResultOfThePageOfTheSmallStartIsCounted(t *testing.T) {
	filled(t, []string{smallStart}, started, "<!-- table: %s -->\n", "\n<!-- /table -->", map[string]func(*testing.T) string{"outcome": outcomeOfTheStart, "sides": sidesOfTheStart(smallTest, 3), "switch": switchOfTheStart})
}

func TestOnlyWhatHoldsInEveryWayStandsInTheEndingAndALossStandsFirst(t *testing.T) {
	seen := map[string]bool{}
	last := -1
	for _, one := range []struct {
		price, right string
		fewer        bool
	}{
		{"worsens", "worse", true}, {"improves", "worse", true}, {"not proven", "worse", true}, {"worsens", "held", true}, {"worsens", "held", false}, {"not proven", "held", true},
		{"not proven", "held", false}, {"improves", "not proven", true}, {"improves", "held", true}, {"improves", "not proven", false}, {"improves", "held", false},
	} {
		rank, says := ending(one.price, one.right, one.fewer)
		if rank < last || seen[says] {
			t.Errorf("%+v: %q stands at %d after %d", one, says, rank, last)
		}
		last, seen[says] = rank, true
	}
	way := func(name, price, right string, with int) startWay {
		return startWay{name, []wayCount{{"gentle", "nothing", price, right, with, 140}}}
	}
	for name, one := range map[string]struct {
		other        startWay
		price, right string
		fewer        bool
		apart        int
	}{
		"the same":        {way("other", "improves", "held", 140), "improves", "held", false, 0},
		"one more right":  {way("other", "improves", "held", 141), "improves", "held", false, 0},
		"one less right":  {way("other", "improves", "held", 139), "improves", "held", true, 1},
		"no longer held":  {way("other", "improves", "not proven", 140), "improves", "not proven", false, 1},
		"more are right":  {way("other", "improves", "better", 141), "improves", "held", false, 1},
		"no longer proof": {way("other", "not proven", "held", 140), "not proven", "held", false, 1},
	} {
		price, right, fewer, apart := agreed([]startWay{way("main", "improves", "held", 140), one.other}, "gentle")
		if price != one.price || right != one.right || fewer != one.fewer || len(apart) != one.apart {
			t.Errorf("%s: got %s, %s, %v, %v", name, price, right, fewer, apart)
		}
	}
}

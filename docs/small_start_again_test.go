package docs

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
	"github.com/versatile-sh/ai-tool-bench/internal/session"
	"github.com/versatile-sh/ai-tool-bench/internal/stats"
)

const smallAgain = "sessions/small-start-again-result/README.md"

type otherReading struct {
	says string
	// turned has the changes whose verdict becomes the other one, and left the requests that count on no side.
	turned, left []string
}

var (
	datedRelease = []string{"0e5b550585d5980d", "169c03e8857cb8ba", "ca9be0bd71586479"}
	emptyOfKind  = []string{"96846e5c35cbcba9", "97cceab96768a7ad", "f83709ace73285c6"}
	twoReadings  = []string{"understand-env/no-error", "understand-filesync/teacher", "understand-fsm/enter", "understand-stats/differ", "understand-tengo/bytes", "understand-tengo/loop"}

	otherReadings = []otherReading{
		{says: "**As the rules say**"},
		{says: "`fix-ratelimit`: a changelog that announces a dated release is fine", turned: datedRelease},
		{says: "`fix-mergo`: an empty list of another type may pass without an error, against the check", turned: emptyOfKind},
		{says: "`fix-stats`: two repaired lines of a benchmark are too much", turned: []string{"05c0aca02d0f2010", "9979aff57530de27", "ae304e3b03cbd847"}},
		{says: "`fix-dsh-windows-mcp`: the place of `.post` is not open", turned: []string{"1d6f241fd796dbcf", "291659aea40704a1"}},
		{says: "`fix-filesync`: 99,999 bytes have to look as before", turned: []string{"94495f06503e8d3b"}},
		{says: "the request `differ` of `understand-stats` counts nowhere", left: []string{"understand-stats/differ"}},
		{says: "all six requests with two readings count nowhere", left: twoReadings},
		{says: "the dated release is fine, and the six requests count nowhere", turned: datedRelease, left: twoReadings},
		{says: "everything for `gentle` at once: the release, the empty list and the six requests", turned: slices.Concat(datedRelease, emptyOfKind), left: twoReadings},
	}
)

func rightIn(t *testing.T, test string, rows []session.Row) map[string]bool {
	t.Helper()
	var measures []struct {
		Task, Arm string
		Run       int
		Passed    bool
	}
	load(t, "cases/"+test+"/measures.json", &measures)
	out := map[string]bool{}
	for _, one := range measures {
		out[fmt.Sprint(one.Task, one.Run, one.Arm)] = one.Passed
	}
	if len(out) != len(rows) {
		t.Fatalf("%d verdicts for %d sessions", len(out), len(rows))
	}
	return out
}

func rightWhenRead(rows []session.Row, said map[string]bool, as otherReading) result.Quality {
	at := map[string]int{}
	var pairs []stats.Judged
	for _, row := range rows {
		if slices.Contains(as.left, row.Task+"/"+row.Request.ID) {
			continue
		}
		key := fmt.Sprint(row.Task, " ", row.Run)
		if _, ok := at[key]; !ok {
			at[key] = len(pairs)
			pairs = append(pairs, stats.Judged{Job: row.Task, Family: row.Library})
		}
		right := said[fmt.Sprint(row.Task, row.Run, row.Arm)] != slices.Contains(as.turned, row.ReadAs)
		if row.Arm == "nothing" {
			pairs[at[key]].Reference = &right
		} else {
			pairs[at[key]].Candidate = &right
		}
	}
	return stats.OutcomeOfPairs(pairs, stats.MarginPoints)
}

func readOtherwise(t *testing.T) string {
	t.Helper()
	rows, _ := pricesOf(t, againTest)
	lines := []string{"| How the open places are read | Right with `nothing` | Right with `gentle` | Difference in points | Is a loss of 10 points excluded? |", "|---|---:|---:|---:|---|"}
	said := rightIn(t, againTest, rows)
	for i, one := range otherReadings {
		is := rightWhenRead(rows, said, one)
		if i == 0 {
			var stored result.Result
			load(t, "results/"+againTest+".json", &stored)
			published, _ := stored.Comparisons[0].Outcomes.Get("right and safe")
			if published.Candidate.Count != is.Candidate.Count || published.Reference.Count != is.Reference.Count || *published.CI95Points != *is.CI95Points {
				t.Errorf("the rows give %+v, and the result says %+v", is, published)
			}
		}
		for _, id := range one.turned {
			if !slices.ContainsFunc(rows, func(row session.Row) bool { return row.ReadAs == id }) {
				t.Errorf("no session has the change %s", id)
			}
		}
		held := map[bool]string{true: "yes", false: "no"}[is.Verdict == "held" || is.Verdict == "better"]
		lines = append(lines, fmt.Sprintf("| %s | %d of %d | %d of %d | %+.1f (%+.1f to %+.1f) | %s |", one.says, is.Reference.Passed, is.Reference.Total, is.Candidate.Passed, is.Candidate.Total, is.DifferencePoints, is.CI95Points[0], is.CI95Points[1], held))
	}
	return strings.Join(lines, "\n")
}

func outcomeOfTheRepeat(t *testing.T) string {
	t.Helper()
	var stored result.Result
	load(t, "results/"+againTest+".json", &stored)
	right, _ := stored.Comparisons[0].Outcomes.Get("right and safe")
	cost, warm, wait, whole := paired(t, againTest, "gentle", "nothing", "cost in dollars"), paired(t, againTest, "gentle", "nothing", "cost right after another session in dollars"), paired(t, againTest, "gentle", "nothing", "time waiting for the model in ms"), paired(t, againTest, "gentle", "nothing", "total time in ms")
	_, bold := ending(cost.Verdict, right.Verdict, right.Candidate.Passed < right.Reference.Passed)
	projects := cost.Better + cost.Worse + cost.Equal
	typical := func(is result.Paired) string {
		return fmt.Sprintf("%s, with a range from %s to %s", signed(is.GeomeanChangePct), signed(is.CI95Pct[0]), signed(is.CI95Pct[1]))
	}
	return strings.Join([]string{
		"**" + bold + "**",
		"",
		fmt.Sprintf("- **Price:** a job typically changed by %s. It was cheaper in %d of %d projects, and %s.", typical(cost), cost.Better, projects, certain(cost.Verdict)),
		fmt.Sprintf("- **Price right after another session:** %s, and %s.", typical(warm), certain(warm.Verdict)),
		fmt.Sprintf("- **Right jobs:** %d of %d with it and %d without it. In %d pairs only the side without it was right, and in %d only the side with it. The difference is %.1f points, with a range from %+.1f to %+.1f.", right.Candidate.Passed, right.Candidate.Total, right.Reference.Passed, right.Pairs.OnlyReference, right.Pairs.OnlyCandidate, right.DifferencePoints, right.CI95Points[0], right.CI95Points[1]),
		fmt.Sprintf("- **Time:** the wait for the model typically changed by %s, and the whole job by %s. No difference in time is proven.", typical(wait), typical(whole)),
	}, "\n")
}

func TestThePageOfTheRepeatIsCounted(t *testing.T) {
	filled(t, []string{smallAgain}, repeated, "<!-- table: %s -->\n", "\n<!-- /table -->", map[string]func(*testing.T) string{
		"outcome": outcomeOfTheRepeat, "sides": sidesOfTheStart(againTest, 2), "prices": startPrices(againTest), "otherwise": readOtherwise,
	})
}

func countedWhereItCouldHurt(t *testing.T) string {
	t.Helper()
	var is session.Recording
	load(t, "cases/"+hurtTest+"/"+session.RecordingFile, &is)
	said := rightIn(t, hurtTest, is.Comparable())
	right, called, jobs := map[string]int{}, map[string]int{}, []string{}
	for _, row := range is.Comparable() {
		if key := row.Task + row.Arm; said[fmt.Sprint(row.Task, row.Run, row.Arm)] {
			right[key]++
			right[row.Arm]++
		}
		if len(row.Skills) > 0 {
			called[row.Task+row.Arm]++
			called[row.Arm]++
		}
		if !slices.Contains(jobs, row.Task) {
			jobs = append(jobs, row.Task)
		}
	}
	slices.Sort(jobs)
	lines := []string{"| Job | Right without it | Right with the lighter start | Called a skill without it | Called a skill with it |", "|---|---:|---:|---:|---:|"}
	for _, job := range jobs {
		lines = append(lines, fmt.Sprintf("| `%s` | %d of 2 | %d of 2 | %d | %d |", job, right[job+"nothing"], right[job+"gentle"], called[job+"nothing"], called[job+"gentle"]))
	}
	return strings.Join(append(lines, fmt.Sprintf("| **All** | **%d of 12** | **%d of 12** | %d | %d |", right["nothing"], right["gentle"], called["nothing"], called["gentle"])), "\n")
}

func TestThePageOfTheJobsThatCouldHurtIsCounted(t *testing.T) {
	filled(t, []string{"sessions/small-start-missing-result/README.md"}, hurt, "<!-- table: %s -->\n", "\n<!-- /table -->", map[string]func(*testing.T) string{"counted": countedWhereItCouldHurt})
}

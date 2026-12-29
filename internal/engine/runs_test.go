package engine

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

const twoRuns = `[
{"task": "a", "side": "raw", "kind": "k", "n": 2, "usd": 4, "ok": true},
{"task": "a", "side": "raw", "kind": "k", "n": 1, "usd": 2, "ok": true},
{"task": "a", "side": "own-tool", "kind": "k", "n": 1, "usd": 0, "ok": false},
{"task": "a", "side": "own-tool", "kind": "k", "n": 2, "usd": 3, "ok": true}
]`

func inRuns(t *testing.T, file, more string) (result.Result, error) {
	t.Helper()
	text := strings.Replace(fmt.Sprintf(head, 1, "a", "")+listed, `arm_field = "side"`, `arm_field = "side"`+"\nrun_field = \"n\"\n"+more, 1)
	r, _, err := Run(t.Context(), load(t, text, map[string]string{"s.json": file}))
	return r, err
}

func TestRunsKeepTheirPartners(t *testing.T) {
	t.Parallel()
	r, err := inRuns(t, twoRuns, "")
	if err != nil {
		t.Fatal(err)
	}
	runs := r.Items[0].Runs
	cost, _ := runs.Values.Get("cost")
	before, _ := cost.Get("raw")
	after, _ := cost.Get("tool")
	if strings.Join(runs.Labels, " ") != "1 2" || *before[0] != 2 || *before[1] != 4 || *after[0] != 0 || *after[1] != 3 {
		t.Errorf("got %+v", runs)
	}
	c := r.Comparisons[0]
	if p := c.Metrics[0].Value; p.Checks.Pairs != 2 || p.Dropped != 0 || p.TotalChangePct != -50 {
		t.Errorf("a zero was lost: %+v", p)
	}
	if q := c.Outcomes[0].Value; q.Pairs == nil || q.Pairs.OnlyReference != 1 || q.Pairs.Pairs != 2 {
		t.Errorf("got %+v", q)
	}
	if r.FirstPart {
		t.Error("a whole recording is marked as a first part")
	}
	if part, err := inRuns(t, twoRuns, "first_part = true"); err != nil || !part.FirstPart {
		t.Errorf("first part %v, %v", part.FirstPart, err)
	}
}

func TestTheListOfJobsGivesTheTypicalChange(t *testing.T) {
	t.Parallel()
	var rows []string
	for job, sides := range map[string]map[string]string{
		"a": {"raw": "1 2 3", "own-tool": "1 1.5 9.5", "other": "2 2 2"},
		"b": {"raw": "4 4 4", "own-tool": "2 null 3", "other": "4 5 9"},
		"c": {"raw": "0 0 0", "own-tool": "0 0 0", "other": "0 1 5"},
		"d": {"raw": "5 null 10", "own-tool": "null 5 6", "other": "6 6 null"},
	} {
		for side, costs := range sides {
			for run, cost := range strings.Fields(costs) {
				library := map[bool]string{true: "one", false: "two"}[job < "c"]
				rows = append(rows, fmt.Sprintf(`{"task": %q, "side": %q, "kind": "k", "library": %q, "n": %d, "usd": %s, "ok": true}`, job, side, library, run+1, cost))
			}
		}
	}
	slices.Sort(rows)
	text := strings.Replace(fmt.Sprintf(head, 4, "a", "")+listed, `arm_field = "side"`, `arm_field = "side"`+"\nrun_field = \"n\"\nfamily_field = \"library\"", 1)
	text = strings.Replace(text, "independent_items = \"each is another file\"\n", "", 1)
	text = strings.Replace(text, "[[comparisons]]", "[[arms]]\nname = \"other\"\nrole = \"control\"\n[[comparisons]]\narm = \"tool\"\nagainst = \"other\"\nthesis = \"smaller\"\n[[comparisons]]\narm = \"other\"\nagainst = \"raw\"\nthesis = \"equal\"\n[[comparisons]]", 1)
	c := load(t, text, map[string]string{"s.json": "[" + strings.Join(rows, ",") + "]"})
	r, texts, err := Run(t.Context(), c)
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range [][3]float64{{2, 4, 2}, {4, 2.5, 6.5}, {0, 0, 2}} {
		cost, _ := r.Items[i].Metrics.Get("cost")
		if len(cost) != 3 || *cost[0].Value != want[0] || *cost[1].Value != want[1] || *cost[2].Value != want[2] || r.Items[i].Means != nil {
			t.Errorf("job %s: %v, and the average run is %v", r.Items[i].ID, cost, want)
		}
	}
	for _, one := range r.Comparisons {
		libraries, before, after := map[string][]float64{}, 0.0, 0.0
		for _, item := range r.Items {
			cost, _ := item.Metrics.Get("cost")
			a, _ := cost.Get(one.Against)
			b, _ := cost.Get(one.Arm)
			if a == nil || b == nil {
				continue
			}
			change := 0.0
			if *a+*b > 0 {
				change = (*b - *a) / (*b + *a)
			}
			libraries[item.Family] = append(libraries[item.Family], change)
			before, after = before+*a, after+*b
		}
		typical := 0.0
		for _, changes := range libraries {
			for _, change := range changes {
				typical += change / float64(len(changes)*len(libraries))
			}
		}
		got := one.Metrics[0].Value
		if want := 100 * ((1+typical)/(1-typical) - 1); math.Abs(got.GeomeanChangePct-want) > 0.051 {
			t.Errorf("%s against %s: the page says %v and its list of jobs %.2f", one.Arm, one.Against, got.GeomeanChangePct, want)
		}
		if got.N != 3 || got.Dropped != 1 || got.ReferenceTotal != before || got.CandidateTotal != after || got.Checks.Pairs != 8 {
			t.Errorf("%s against %s: %+v %+v, and the list of jobs adds up to %v and %v", one.Arm, one.Against, got, got.Checks, before, after)
		}
		for _, side := range r.Standings {
			if score, _ := side.Scores.Get("cost"); side.Arm == one.Arm && (score.Total != after || one.Against == "raw" && *score.ChangePct != got.GeomeanChangePct) {
				t.Errorf("the scoreboard says %+v of %s, and the comparison %+v", score, side.Arm, got)
			}
		}
	}
	old := r
	old.Items = slices.Clone(r.Items)
	middle := 1.5
	old.Items[0].Metrics = result.Ordered[result.Ordered[*float64]]{{Key: "cost", Value: result.Ordered[*float64]{{Key: "raw", Value: &middle}, {Key: "tool", Value: &middle}, {Key: "other", Value: &middle}}}}
	again, err := Settle(c, old, texts)
	if err != nil {
		t.Fatal(err)
	}
	if same, err := equal(r, again); err != nil || !same {
		t.Errorf("an older number of a job stayed: %+v (%v)", again.Items[0].Metrics, err)
	}
}

func TestATimeThatWasLeftOutStopsNothing(t *testing.T) {
	t.Parallel()
	for name, times := range map[string][4]string{
		"no run has a time":            {"null", "null", "null", "null"},
		"no pair of runs has its time": {"5", "null", "null", "4"},
	} {
		var rows []string
		for i, one := range []struct{ side, run string }{{"raw", "1"}, {"raw", "2"}, {"own-tool", "1"}, {"own-tool", "2"}} {
			rows = append(rows, fmt.Sprintf(`{"task": "a", "side": %q, "kind": "k", "n": %s, "usd": 2, "ok": true, "ms": %s}`, one.side, one.run, times[i]))
		}
		text := strings.Replace(fmt.Sprintf(head, 1, "a", "")+listed, `arm_field = "side"`, `arm_field = "side"`+"\nrun_field = \"n\"", 1)
		text += "[[metrics]]\nname = \"time\"\nfield = \"ms\"\n"
		r, _, err := Run(t.Context(), load(t, text, map[string]string{"s.json": "[" + strings.Join(rows, ",") + "]"}))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if score, _ := r.Standings[1].Scores.Get("time"); score.ChangePct != nil || score.CI95Pct != nil {
			t.Errorf("%s: a change without a pair: %+v", name, score)
		}
		if cost, _ := r.Standings[1].Scores.Get("cost"); cost.N != 1 || cost.ChangePct == nil {
			t.Errorf("%s: the cost is lost as well: %+v", name, cost)
		}
	}
}

func TestANumberThatIsOnlyShownIsNoQuestion(t *testing.T) {
	t.Parallel()
	var rows []string
	for library := range 9 {
		for _, side := range []string{"raw", "own-tool"} {
			cost := map[string]string{"raw": "2", "own-tool": "1"}[side]
			rows = append(rows, fmt.Sprintf(`{"task": "t%d", "side": %q, "kind": "k%d", "n": 1, "usd": %s, "ok": true, "ms": %s, "calls": %s, "safe": %v}`, library, side, library, cost, cost, cost, side == "raw"))
		}
	}
	const more = "\n[[metrics]]\nname = \"calls\"\nfield = \"calls\"\n[[metrics]]\nname = \"time\"\nfield = \"ms\"\nquestion = false\n[[metrics]]\nname = \"safe\"\nfield = \"safe\"\nyes_no = true\nquestion = false\n"
	text := strings.Replace(fmt.Sprintf(head, 9, "t0", "")+listed, `arm_field = "side"`, `arm_field = "side"`+"\nrun_field = \"n\"\nfamily_field = \"kind\"\n", 1) + more
	text = strings.Replace(text, "independent_items = \"each is another file\"\n", "", 1)
	r, _, err := Run(t.Context(), load(t, text, map[string]string{"s.json": "[" + strings.Join(rows, ",") + "]"}))
	if err != nil {
		t.Fatal(err)
	}
	c := r.Comparisons[0]
	calls, _ := c.Metrics.Get("calls")
	time, _ := c.Metrics.Get("time")
	safe, _ := c.Outcomes.Get("safe")
	if calls.Verdict != "improves" || calls.Settled.Questions != 2 {
		t.Errorf("the metric that is asked: %+v", calls)
	}
	if time.Verdict != result.NotAsked || time.Settled != nil || time.Says != "" || time.Better != 9 || time.CI95Pct == nil {
		t.Errorf("the metric that is only shown: %+v", time)
	}
	if safe.Verdict != result.NotAsked || safe.Pairs.Alone != result.NotAsked || safe.Pairs.Questions != 0 || safe.Worse != 9 {
		t.Errorf("the check that is only shown: %+v", safe)
	}
}

func TestACheckThatIsAskedLateMakesTheOthersHarderAndGetsNoVerdict(t *testing.T) {
	t.Parallel()
	var rows []string
	for library := range 9 {
		for _, side := range []string{"raw", "own-tool"} {
			cost := map[string]string{"raw": "2", "own-tool": "1"}[side]
			rows = append(rows, fmt.Sprintf(`{"task": "t%d", "side": %q, "kind": "k%d", "n": 1, "usd": %s, "ok": true, "calls": %s}`, library, side, library, cost, cost))
		}
	}
	base := strings.Replace(fmt.Sprintf(head, 9, "t0", "")+listed, `arm_field = "side"`, `arm_field = "side"`+"\nrun_field = \"n\"\nfamily_field = \"kind\"\n", 1) + "\n[[metrics]]\nname = \"calls\"\nfield = \"calls\"\n"
	base = strings.Replace(base, "independent_items = \"each is another file\"\n", "", 1)
	late := strings.Replace(base, "yes_no = true", "yes_no = true\nasked_late = true", 1)
	if late == base {
		t.Fatal("the case has no yes or no")
	}
	for text, want := range map[string][2]string{base: {result.QualityNotProven, result.SavesQualityNotProven}, late: {result.NotAsked, result.SavesQualityNotMeasured}} {
		r, _, err := Run(t.Context(), load(t, text, map[string]string{"s.json": "[" + strings.Join(rows, ",") + "]"}))
		if err != nil {
			t.Fatal(err)
		}
		c := r.Comparisons[0]
		calls, _ := c.Metrics.Get("calls")
		if got := [2]string{c.Outcomes[0].Value.Verdict, c.State}; got != want || calls.Settled.Questions != 2 {
			t.Errorf("got %v and %d questions, want %v and 2", got, calls.Settled.Questions, want)
		}
	}
}

func TestRunsThatCannotBePairedAreRefused(t *testing.T) {
	t.Parallel()
	for name, file := range map[string]string{
		"must be there once":        strings.Replace(twoRuns, `"n": 2, "usd": 3`, `"n": 1, "usd": 3`, 1),
		"is not a yes or no of one": strings.Replace(twoRuns, `"ok": false`, `"ok": "4/5"`, 1),
		`run "" must be there once`: strings.Replace(twoRuns, `"n": 2, "usd": 3`, `"usd": 3`, 1),
	} {
		if _, err := inRuns(t, file, ""); err == nil || !strings.Contains(err.Error(), name) {
			t.Errorf("%s: got %v", name, err)
		}
	}
}

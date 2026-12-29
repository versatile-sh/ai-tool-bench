package docs

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/session"
	"github.com/versatile-sh/ai-tool-bench/internal/stats"
)

const (
	startPriceFile = "docs/whole-start.json"
	startDraws     = 10_000
)

type startChange struct {
	TotalChangePct float64    `json:"total_change_pct"`
	CI95Pct        [2]float64 `json:"ci95_pct"`
	Calculated     bool       `json:"calculated,omitempty"`
}

type startPrice struct {
	Test     string      `json:"test"`
	Side     string      `json:"side"`
	Jobs     int         `json:"jobs"`
	Projects int         `json:"projects"`
	Pairs    int         `json:"pairs"`
	Alone    startChange `json:"alone"`
	Soon     startChange `json:"right_after_another"`
	Stored   startChange `json:"start_in_the_cache"`
}

func startInTheCache(row session.Row, price session.Price) float64 {
	first := row.Trace.Requests[0].Tokens
	return *row.CostUSD - (float64(first.Input)*(price.Input-price.CacheRead)+
		float64(first.CacheWrite5m)*(price.CacheWrite5m-price.CacheRead)+
		float64(first.CacheWrite1h)*(price.CacheWrite1h-price.CacheRead))/1e6
}

func pairsOfTheStart(rows []session.Row, side string, of func(session.Row) float64) (runs []stats.Used) {
	type run struct {
		task string
		n    int
	}
	at := map[run]*stats.Used{}
	var order []run
	for _, row := range rows {
		if row.Arm != side && row.Arm != "nothing" {
			continue
		}
		key := run{row.Task, row.Run}
		if at[key] == nil {
			at[key], order = &stats.Used{Job: row.Task, Family: row.Library}, append(order, key)
		}
		if row.Arm == side {
			at[key].Candidate = new(of(row))
		} else {
			at[key].Reference = new(of(row))
		}
	}
	for _, key := range order {
		runs = append(runs, *at[key])
	}
	return runs
}

func rangeOfTheTotal(runs []stats.Used) [2]float64 {
	type sum struct {
		reference, candidate float64
		pairs                int
	}
	jobs, families := map[string]sum{}, map[string]string{}
	for _, one := range runs {
		if one.Reference == nil || one.Candidate == nil {
			continue
		}
		is := jobs[one.Job]
		jobs[one.Job], families[one.Job] = sum{is.reference + *one.Reference, is.candidate + *one.Candidate, is.pairs + 1}, one.Family
	}
	projects := map[string]sum{}
	for job, is := range jobs {
		all, each := projects[families[job]], float64(is.pairs)
		projects[families[job]] = sum{all.reference + is.reference/each, all.candidate + is.candidate/each, 0}
	}
	names := []string{}
	for name := range projects {
		names = append(names, name)
	}
	slices.Sort(names)
	random, changes := rand.New(rand.NewPCG(20261228, 0)), make([]float64, startDraws)
	for i := range changes {
		var drawn sum
		for range names {
			is := projects[names[random.IntN(len(names))]]
			drawn.reference, drawn.candidate = drawn.reference+is.reference, drawn.candidate+is.candidate
		}
		changes[i] = 100 * (drawn.candidate/drawn.reference - 1)
	}
	slices.Sort(changes)
	cut := startDraws / 40
	return [2]float64{toTenth(changes[cut]), toTenth(changes[startDraws-1-cut])}
}

func toTenth(v float64) float64 { return math.Round(v*10) / 10 }

func pricesOfTheStart(t *testing.T) (out []startPrice) {
	t.Helper()
	for _, start := range []struct{ test, arm string }{{smallTest, "gentle"}, {smallTest, "four-tools"}, {againTest, "gentle"}} {
		rows, price := pricesOf(t, start.test)
		one := startPrice{Test: start.test, Side: start.arm}
		for _, way := range []struct {
			into       *startChange
			published  string
			calculated bool
			of         func(session.Row) float64
		}{
			{&one.Alone, "cost in dollars", false, func(row session.Row) float64 { return *row.AloneUSD }},
			{&one.Soon, "cost right after another session in dollars", false, func(row session.Row) float64 { return *row.CostUSD }},
			{&one.Stored, "", true, func(row session.Row) float64 { return startInTheCache(row, price) }},
		} {
			runs := pairsOfTheStart(rows, start.arm, way.of)
			is := stats.CompareRuns(runs, "", 0, false)
			*way.into = startChange{is.TotalChangePct, rangeOfTheTotal(runs), way.calculated}
			one.Jobs, one.Projects, one.Pairs = is.N, is.Independent, is.Checks.Pairs
			if way.published == "" {
				continue
			}
			if says := paired(t, start.test, start.arm, "nothing", way.published).TotalChangePct; says != is.TotalChangePct {
				t.Errorf("%s, %s, %s: the sessions give %.1f%%, and the result says %.1f%%", start.test, start.arm, way.published, is.TotalChangePct, says)
			}
		}
		out = append(out, one)
	}
	return out
}

func startPrices(test string) func(*testing.T) string {
	return func(t *testing.T) string {
		t.Helper()
		lines := []string{"| Start | The session stands alone | Right after another session | All of the start is in the cache already (calculated) |", "|---|---|---|---|"}
		said := func(is startChange) string {
			return fmt.Sprintf("%s (%s to %s)", signed(is.TotalChangePct), signed(is.CI95Pct[0]), signed(is.CI95Pct[1]))
		}
		for _, one := range pricesOfTheStart(t) {
			if one.Test != test {
				continue
			}
			lines = append(lines, fmt.Sprintf("| `%s` | %s | %s | %s |", one.Side, said(one.Alone), said(one.Soon), said(one.Stored)))
		}
		return strings.Join(lines, "\n")
	}
}

func TestTheFileOfTheSmallerStartsIsCountedFromTheSessions(t *testing.T) {
	raw, err := json.MarshalIndent(pricesOfTheStart(t), "", " ")
	if err != nil {
		t.Fatal(err)
	}
	raw = append(raw, '\n')
	path := filepath.Join(root(t), startPriceFile)
	if *update {
		if err := os.WriteFile(path, raw, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if stored, err := os.ReadFile(path); err != nil || !bytes.Equal(stored, raw) {
		t.Errorf("%s is out of date (%v); write it with: go test ./docs -run %s -update", startPriceFile, err, t.Name())
	}
}

func TestAStartInTheCacheIsReadAgainAndNotStored(t *testing.T) {
	price := session.Price{Input: 2, CacheWrite5m: 2.5, CacheWrite1h: 4, CacheRead: 0.10, Output: 10}
	row := session.Row{Trace: &session.Trace{Requests: []session.Ask{
		{Tokens: session.Tokens{Input: 2, CacheWrite1h: 1000, CacheRead: 9000, Output: 50}},
		{Tokens: session.Tokens{Input: 2, CacheWrite1h: 400, CacheRead: 10000, Output: 20}},
	}}}
	row.CostUSD = new((4*2 + 1400*4 + 19000*0.10 + 70*10) / 1e6)
	want := (2*2 + 400*4 + (10002+10000)*0.10 + 70*10) / 1e6
	if got := startInTheCache(row, price); math.Abs(got-want) > 1e-12 {
		t.Errorf("%g, want %g", got, want)
	}
}

func TestTheRangeOfATotalDrawsWholeProjects(t *testing.T) {
	runs := []stats.Used{}
	for project := range 16 {
		for job := range 3 {
			runs = append(runs, stats.Used{Job: fmt.Sprint(project, "-", job), Family: fmt.Sprint(project), Reference: new(1.0), Candidate: new(0.8)})
		}
	}
	if got := rangeOfTheTotal(runs); got != [2]float64{-20, -20} {
		t.Errorf("sixteen projects with the same change have the range %v", got)
	}
	runs[0].Candidate = nil
	if got := rangeOfTheTotal(runs); got != [2]float64{-20, -20} {
		t.Errorf("a pair without one side counts: %v", got)
	}
	runs[1].Candidate = new(1.6)
	if got := rangeOfTheTotal(runs); got[0] != -20 || got[1] <= -20 {
		t.Errorf("one other project does not widen the range: %v", got)
	}
}

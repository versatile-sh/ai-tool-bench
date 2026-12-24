package session

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/sandbox"
)

var fourPrices = Price{Input: 1, CacheWrite5m: 1.25, CacheWrite1h: 2, CacheRead: 0.1}

func TestASessionThatStoredNothingPaysWhatTheOthersPaid(t *testing.T) {
	const million = 1_000_000
	session := func(fresh, short, long, gift int) Row {
		used := Tokens{Input: fresh, CacheWrite5m: short, CacheWrite1h: long, CacheRead: gift}
		return Row{Tokens: used, Models: map[string]Tokens{"m": used}, BorrowedTokens: gift}
	}
	hour, minutes, nothing := session(0, 0, 20, million), session(0, 10, 0, million), session(million, 0, 0, million)
	later := hour
	later.Second = []Row{nothing}
	for name, c := range map[string]struct {
		rows []Row
		plan Estimate
		want float64
		err  error
	}{
		"its own kind before that of the others": {[]Row{hour, minutes}, Estimate{CacheWrite1h: 1}, 1.25, nil},
		"the kind of the others":                 {[]Row{hour, nothing}, Estimate{CacheWrite5m: 1}, 3, nil},
		"the kind that is more common":           {[]Row{hour, minutes, nothing}, Estimate{CacheWrite5m: 1}, 3, nil},
		"the first session of the same talk":     {[]Row{later}, Estimate{CacheWrite5m: 1}, 5, nil},
		"five minutes in the plan":               {[]Row{nothing}, Estimate{CacheWrite5m: 1}, 2.25, nil},
		"an hour in the plan":                    {[]Row{nothing}, Estimate{CacheWrite1h: 1}, 3, nil},
		"nobody knows":                           {[]Row{nothing}, Estimate{}, 0, errKeeps},
		"nobody has to know":                     {[]Row{session(million, 0, 0, 0)}, Estimate{}, 1, nil},
	} {
		rec := Recording{Model: "m", Sessions: c.rows}
		err := rec.price(&Plan{Prices: map[string]Price{"m": fourPrices}, Estimate: c.plan})
		last := rec.Sessions[len(rec.Sessions)-1].total()
		if !errors.Is(err, c.err) || (last.AloneUSD == nil) != (c.err != nil) || c.err == nil && math.Abs(*last.AloneUSD-c.want) > 1e-3 {
			t.Errorf("%s: %+v and not $%v, %v", name, last, c.want, err)
		}
	}
}

func TestLookAndThePageNameTheSessionsThatFoundTheirWholeText(t *testing.T) {
	p := realPlan(t)
	rec := madeUp(t, p, p.Sizes["normal"])
	for i := range rec.Sessions {
		row, used := &rec.Sessions[i], Tokens{CacheRead: 100, CacheWrite1h: 5}
		if row.Arm == "rtk" && row.Run == 1 {
			used.CacheWrite1h = 0
		}
		row.BorrowedTokens, row.Tokens, row.Models = 100, used, map[string]Tokens{p.Model: used}
		row.Trace.Requests[0].Tokens, row.Trace.Requests[1].Tokens = used, Tokens{}
	}
	const found = "41 of 864 sessions found their whole text in the cache (rtk 41). They are counted at the price of storing it."
	if c, _, _ := publish(t, p, rec); !strings.Contains(c.Limits, " "+found) {
		t.Errorf("the page says %q", c.Limits)
	}
	look := p.Look(rec, p.Sizes["normal"], p.Sizes["normal"], []string{"rtk"})
	if !slices.ContainsFunc(look.Notes, func(note string) bool { return strings.HasPrefix(note, found) }) {
		t.Errorf("look says %q", look.Notes)
	}
	rec.Sessions = slices.DeleteFunc(rec.Sessions, func(row Row) bool { return row.Run == 1 })
	if found := p.foundAll(rec.Sessions); found != "" {
		t.Errorf("without these sessions it still says %q", found)
	}
}

func TestAnOlderPriceIsCountedAgainFromTheTokens(t *testing.T) {
	s := newStage()
	s.say = func(arm string, _ sandbox.Box) ([]string, int) {
		stored := map[bool]int{true: 0, false: 10}[arm == "one"]
		return []string{
			fmt.Sprintf(`{"event":"usage","id":"a","model":"m","tokens":{"cache_read":1000000,"cache_write_1h":%d}}`, stored),
			`{"event":"answer","id":"a","model":"m"}`, `{"event":"end","final":{"ok":true}}`,
		}, 0
	}
	r := recorder(t, s, 2, 100)
	r.Plan.Prices["m"] = fourPrices
	right := func(when string, rec *Recording) {
		t.Helper()
		for _, row := range rec.Sessions {
			if math.Abs(*row.AloneUSD-2) > 1e-3 || math.Abs(*row.CostUSD-0.1) > 1e-3 {
				t.Errorf("%s: %s pays $%v and $%v", when, row.Arm, *row.AloneUSD, *row.CostUSD)
			}
		}
	}
	right("recorded", record(t, r))
	_, old := saved(t, r)
	for i := range old.Sessions {
		if old.Sessions[i].Arm == "one" {
			old.Sessions[i].AloneUSD = new(1.25)
		}
	}
	if err := old.save(r.guard, r.file()); err != nil {
		t.Fatal(err)
	}
	rec, err := r.Plan.Read(r.Out)
	if err != nil || rec.Repriced != 2 {
		t.Fatalf("%d sessions got another price, not 2: %v", rec.Repriced, err)
	}
	right("read", rec)
	j := judging(r, nil)
	j.Compare = true
	if out := judged(t, j); out.Repriced != 2 {
		t.Errorf("a comparison counts %d prices", out.Repriced)
	}
	if again, err := r.Plan.Read(r.Out); err != nil || again.Repriced != 2 {
		t.Errorf("a comparison changed the recording: %d, %v", again.Repriced, err)
	}
	j.Compare = false
	if out := judged(t, j); out.Repriced != 2 || out.Judged != 0 {
		t.Errorf("judged %+v", out)
	}
	_, rec = saved(t, r)
	right("judged", rec)
	if out := judged(t, j); out.Repriced != 0 {
		t.Errorf("%d prices changed twice", out.Repriced)
	}
}

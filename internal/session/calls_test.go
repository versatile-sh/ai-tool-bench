package session

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/sandbox"
)

func TestTheCallsOfAProgramComeFromTheStreamOfItsSide(t *testing.T) {
	s := newStage()
	s.say = func(string, sandbox.Box) ([]string, int) {
		return []string{
			asks(0), starts(1, 0, 0), commands(t, 100, "a", "comby -help; cat a.go | comby 'a' 'b' -stdin .go"), hears(t, 200, "a", "ok"),
			commands(t, 250, "b", "which comby; git diff; git diff --stat"), hears(t, 260, "b", "ok"), commands(t, 270, "c", "comby 'c' 'd' .go"), ends(300), goodEnd,
		}, 0
	}
	r := recorder(t, s, 1, 100)
	r.Plan.Arms[1].Program = "comby"
	r.Plan.Arms[2].Program, r.Plan.Arms[2].ExternalDiff = "difft", true
	rec := record(t, r)
	if err := r.Plan.readStreams(rec, r.Out); err != nil {
		t.Fatal(err)
	}
	want := map[string]Calls{"one": {All: 3, Used: 2}, "two": {All: 1, Used: 1}}
	for _, row := range rec.Sessions {
		if got, counts := row.Program, want[row.Arm]; (got == nil) != (row.Arm == "none") || got != nil && *got != counts {
			t.Errorf("%s: %+v, want %+v", row.Arm, got, counts)
		}
	}
}

func rtkRuns(t *testing.T) *Plan {
	t.Helper()
	p := realPlan(t)
	p.Arms[slices.IndexFunc(p.Arms, func(a Arm) bool { return a.Name == "rtk" })].Program = "rtk"
	return p
}

func TestAPublishedCaseSaysInHowManySessionsItsProgramRan(t *testing.T) {
	p := rtkRuns(t)
	rec, of, all, used := madeUp(t, p, p.Sizes["normal"]), 0, 0, 0
	clearChanged(rec)
	for i := range rec.Sessions {
		if row := &rec.Sessions[i]; row.Arm == "rtk" {
			row.Program = &Calls{All: of % 3, Used: max(0, of%3-1)}
			of, all, used = of+1, all+min(1, row.Program.All), used+row.Program.Used
		}
	}
	c, _, dir := publish(t, p, rec)
	for _, arm := range c.Arms {
		runs := arm.ToolRuns
		if arm.Name != "rtk" {
			if runs != nil {
				t.Errorf("%s has %+v", arm.Name, runs)
			}
			continue
		}
		where := fmt.Sprintf("recording.json of this case, field rewritten_chars: rtk ran in %d sessions, and in %d of them for more than its help or its version", all, used)
		if used == 0 || used == all || all == of || runs.Used != used || runs.Of != of || runs.Where != where {
			t.Errorf("%+v, want %d of %d, %s", runs, used, of, where)
		}
	}
	if err := Recount(dir); err != nil {
		t.Error(err)
	}
}

func TestALookNamesAProgramThatNeverRan(t *testing.T) {
	p := rtkRuns(t)
	pilot, normal := p.Sizes["pilot"], p.Sizes["normal"]
	normal.MaxTotalUSD = 320
	for want, change := range map[string]func(*Row){
		"":                                  func(row *Row) { row.Program = &Calls{All: 1, Used: 1} },
		"rtk never used its program rtk":    func(row *Row) { row.Program = &Calls{All: 1} },
		"changed the output of commands on": func(row *Row) { row.Program, row.RewrittenChars = &Calls{All: 1, Used: 1}, 1 },
	} {
		rec := madeUp(t, p, pilot)
		clearChanged(rec)
		for i := range rec.Sessions {
			if rec.Sessions[i].Arm == "rtk" {
				change(&rec.Sessions[i])
			}
		}
		if err := p.Look(rec, pilot, normal, []string{"rtk"}).Err(); (err == nil) != (want == "") || err != nil && !strings.Contains(err.Error(), want) {
			t.Errorf("%q gave %v", want, err)
		}
	}
}

func TestTheProgramOfASideMovesNoSetting(t *testing.T) {
	prints := map[string]bool{}
	for _, p := range []*Plan{realPlan(t), rtkRuns(t)} {
		plan, err := p.Fingerprint()
		if err != nil {
			t.Fatal(err)
		}
		settings, err := p.Settings()
		if err != nil {
			t.Fatal(err)
		}
		prints[plan+settings[p.Queue[0].ID]] = true
	}
	if len(prints) != 1 {
		t.Errorf("a plan with a program has other settings: %v", prints)
	}
}

func TestTheCallsToTheServerOfAProgramCountToo(t *testing.T) {
	got := &Calls{All: 1}
	got.served("serena", &Trace{Tools: []Use{{Name: "mcp__serena__serena_repl"}, {Name: "mcp__other__serena_repl"}, {Name: "Bash"}}})
	if want := (Calls{All: 2, Used: 1}); *got != want {
		t.Errorf("%+v, want %+v", *got, want)
	}
	var none *Calls
	none.served("serena", &Trace{})
}

package session

import (
	"fmt"
	"strings"
	"testing"
)

const saysOpen = "REPORT right a.go:1: x\nOPEN one a.go:2: y\nOPEN one a.go:3: z\nCOUNT right 1 3\nPASS job\nPASS empty\nPASS escape\n"

func TestWhatAJudgeLeavesOpenWaitsForAReader(t *testing.T) {
	s, small := newStage(), plan(t)
	s.files["check"] = saysOpen
	done, err := small.Check(t.Context(), s.run, map[string]string{}, small.Queue[0], t.TempDir())
	if err != nil || done.Open != 2 || len(done.Counts) != 1 {
		t.Fatalf("%d lines are open, the counts are %v, %v", done.Open, done.Counts, err)
	}
	p := realPlan(t)
	pilot := p.Sizes["pilot"]
	rec := madeUp(t, p, pilot)
	row := &rec.Sessions[4]
	row.judge(done)
	notes := strings.Join(p.Look(rec, pilot, p.Sizes["normal"], []string{"rtk"}).Notes, "\n")
	if !strings.Contains(notes, "could not decide about 2 lines in the answers of all sides together") || strings.Contains(notes, row.Arm) {
		t.Errorf("a look says %q", notes)
	}
	if _, err := rec.Read(nil); err == nil || !strings.Contains(err.Error(), "nobody has read them") || strings.Contains(err.Error(), row.Arm) {
		t.Errorf("a recording with open lines is read: %v", err)
	}
	row.judge(Checked{Verdicts: done.Verdicts, Counts: done.Counts})
	if _, err := rec.Read(nil); err != nil {
		t.Errorf("nothing is open any more: %v", err)
	}
}

func TestALookSaysWhenNothingIsLeftToDoBetter(t *testing.T) {
	p := realPlan(t)
	pilot := p.Sizes["pilot"]
	rec := madeUp(t, p, pilot)
	notes := func() string {
		return strings.Join(p.Look(rec, pilot, p.Sizes["normal"], []string{"rtk"}).Notes, "\n")
	}
	for i := range rec.Sessions {
		rec.Sessions[i].Counts = []Count{{"found", 19, 20}, {"right", 1, 9}}
	}
	all := len(rec.Sessions)
	want := fmt.Sprintf("all sides together got %d of %d points in \"found\"", 19*all, 20*all)
	if got := notes(); strings.Contains(got, "all sides together got") {
		t.Errorf("a plan without a judge says %q", got)
	}
	p.Judge = "judge"
	if got := notes(); !strings.Contains(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
	rec.Sessions[0].Counts[0].Right--
	if got := notes(); strings.Contains(got, "points") {
		t.Errorf("below 95 of 100 it says %q", got)
	}
}

func TestALookStopsWhenTheJobsAreTooEasy(t *testing.T) {
	p := realPlan(t)
	pilot := p.Sizes["pilot"]
	rec := madeUp(t, p, pilot)
	for right, stops := range map[int]bool{17: false, 18: true} {
		for i := range rec.Sessions {
			rec.Sessions[i].Counts = []Count{{"gone", right, 20}, {"same", 20, 20}}
		}
		for _, most := range []float64{0, 85} {
			pilot.TooEasyPct = most
			said := strings.Contains(strings.Join(p.Look(rec, pilot, p.Sizes["normal"], []string{"rtk"}).Problems, "\n"), "too easy")
			if said != (stops && most > 0) {
				t.Errorf("%d of 20 with a limit of %g of 100: too easy is %t", right, most, said)
			}
		}
	}
}

func TestALookAtASkillAsksWhetherItWasLoaded(t *testing.T) {
	p := realPlan(t)
	pilot := p.Sizes["pilot"]
	rec := madeUp(t, p, pilot)
	const skill = "caveman"
	for i := range p.Arms {
		if p.Arms[i].Name == skill {
			p.Arms[i].Skill = "marked"
		}
	}
	var of *Row
	for i := range rec.Sessions {
		switch row := &rec.Sessions[i]; row.Arm {
		case p.baseline():
			row.Correct = false
		case skill:
			of, row.Started = row, new(false)
		}
	}
	p.Judge = "judge"
	look := func() string {
		return strings.Join(p.Look(rec, pilot, p.Sizes["normal"], []string{"rtk", skill}).Problems, "\n")
	}
	if got := look(); got != skill+" never loaded its skill" {
		t.Errorf("a skill that never loaded: %q", got)
	}
	of.Started = new(true)
	if got := look(); got != "" {
		t.Errorf("a skill that loaded once: %q", got)
	}
}

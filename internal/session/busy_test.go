package session

import (
	"context"
	"errors"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/versatile-sh/ai-tool-bench/internal/sandbox"
)

func looks(s *stage, says ...float64) (busy func(context.Context) (float64, error), begun *[]int) {
	begun = &[]int{}
	return func(context.Context) (float64, error) {
		s.mu.Lock()
		defer s.mu.Unlock()
		*begun = append(*begun, len(s.started))
		return says[min(len(*begun), len(says))-1], nil
	}, begun
}

func TestARoundWaitsUntilTheComputerIsQuiet(t *testing.T) {
	s := newStage()
	r := recorder(t, s, 2, 100)
	var log strings.Builder
	busy, begun := looks(s, 80, 25, 24.9, 3)
	r.Log, r.LookAgain, r.LongestWait, r.Busy = &log, time.Millisecond, time.Hour, busy
	rec := record(t, r)
	if len(*begun) != 4 || (*begun)[2] != 0 || (*begun)[3] != 3 {
		t.Errorf("sessions had started at each look: %v", *begun)
	}
	if len(rec.Sessions) != 6 || *rec.Sessions[0].BusyBefore != 24.9 || *rec.Sessions[2].BusyBefore != 24.9 || *rec.Sessions[5].BusyBefore != 3 {
		t.Errorf("%d sessions, the first after %v", len(rec.Sessions), *rec.Sessions[0].BusyBefore)
	}
	for _, row := range rec.Sessions {
		if row.StartedBusy || row.waited() || row.besideWork() {
			t.Errorf("%s run %d waited and still counts as busy", row.Arm, row.Run)
		}
	}
	if text := log.String(); strings.Count(text, "the computer is busy") != 1 || strings.Count(text, "quiet again") != 1 {
		t.Errorf("the log says %q", text)
	}
}

func TestAComputerThatNeverGetsQuietIsRecordedWithoutTimesOfCommands(t *testing.T) {
	s := newStage()
	r := recorder(t, s, 3, 100)
	var log strings.Builder
	busy, begun := looks(s, 99)
	r.Log, r.LookAgain, r.LongestWait, r.Busy = &log, time.Millisecond, 20*time.Millisecond, busy
	rec := record(t, r)
	if len(rec.Sessions) != 9 || !slices.Equal((*begun)[len(*begun)-2:], []int{3, 6}) || (*begun)[len(*begun)-3] != 0 {
		t.Errorf("%d sessions; a later round must look once and go on: %v", len(rec.Sessions), *begun)
	}
	for _, m := range rec.Measures() {
		if m.TotalMS == nil || m.ModelTimesLeftOut || m.ToolMS != nil || !m.ToolTimesLeftOut {
			t.Errorf("%s run %d has the wrong times: %+v", m.Arm, m.Run, m)
		}
		if m.CostUSD == nil || m.Passed == nil || m.FreshInput == 0 {
			t.Errorf("%s run %d lost more than its times: %+v", m.Arm, m.Run, m)
		}
	}
	if text := log.String(); strings.Count(text, "the computer is busy") != 1 || strings.Count(text, "start anyway") != 1 || strings.Contains(text, "quiet again") {
		t.Errorf("the log says %q", text)
	}
}

func TestOnlyTheRoundsThatStartedOnABusyComputerLoseTheTimesOfCommands(t *testing.T) {
	s := newStage()
	r := recorder(t, s, 4, 100)
	var log strings.Builder
	r.Log = &log
	r.Busy, _ = looks(s, 50, 50, 5, 50)
	rec := record(t, r)
	for _, m := range rec.Measures() {
		if want := m.Run != 3; m.ToolTimesLeftOut != want || (m.ToolMS == nil) != want || m.ModelTimesLeftOut || m.TotalMS == nil {
			t.Errorf("%s run %d: %+v", m.Arm, m.Run, m)
		}
	}
	if text := log.String(); strings.Count(text, "start anyway") != 2 || strings.Count(text, "quiet again") != 1 {
		t.Errorf("the log says %q", text)
	}
}

func TestNoSessionStartsWithoutALook(t *testing.T) {
	r := recorder(t, newStage(), 1, 100)
	r.LookAgain, r.LongestWait, r.Busy = time.Millisecond, time.Hour, func(context.Context) (float64, error) { return 99, nil }
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Millisecond)
	defer cancel()
	if rec, err := r.Record(ctx); !errors.Is(err, context.DeadlineExceeded) || len(rec.Sessions) != 0 || rec.ReservedUSD != 0 {
		t.Errorf("a stopped wait gave %v", err)
	}
	r = recorder(t, newStage(), 1, 100)
	r.Busy = func(context.Context) (float64, error) { return 0, os.ErrNotExist }
	if rec, err := r.Record(t.Context()); !errors.Is(err, os.ErrNotExist) || len(rec.Sessions) != 0 {
		t.Errorf("an unknown load gave %v", err)
	}
	old := newStage()
	old.waits[0] = old.waits[0][:1]
	if _, err := recorder(t, old, 1, 100).Record(t.Context()); err == nil || len(old.started) != 0 {
		t.Errorf("a container that cannot say its waits gave %v and %d sessions", err, len(old.started))
	}
	r = recorder(t, newStage(), 1, 100)
	r.Busy = nil
	if _, err := r.Record(t.Context()); err == nil {
		t.Error("a recorder that never looks at the load was started")
	}
}

func TestOnlyTheChosenProcessorsCount(t *testing.T) {
	const before = `cpu  400 0 400 9000 100 0 0 0 0 0
cpu0 100 0 100 1000 50 0 0 0 0 0
cpu1 100 0 100 1000 50 0 0 0 0 0
cpu10 100 0 100 1000 50 0 0 0 0 0
intr 5
`
	const after = `cpu  900 0 900 9900 200 0 0 0 0 0
cpu0 105 2 105 1170 65 1 1 1 0 0
cpu1 250 0 130 1020 50 0 0 0 150 0
cpu10 100 0 100 1200 50 0 0 0 0 0
intr 9
`
	for processors, want := range map[string]float64{"0": 7.5, "10": 0, "0,10": 7.5, "1": 90, "10,1,0": 90} {
		if got, err := busiest(before, after, strings.Split(processors, ",")); err != nil || got != want {
			t.Errorf("%s: %v %v", processors, got, err)
		}
	}
	for name, now := range map[string]string{"2": after, "0": before, "1": strings.Replace(after, "cpu1 250", "cpu1 many", 1)} {
		if got, err := busiest(before, now, []string{name}); err == nil {
			t.Errorf("processor %s without figures counts as %v", name, got)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	works, stopped := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(stopped)
		_, _ = Containers(ctx, sandbox.Box{}, "echo up; exec 2>&1; while :; do :; done", func(time.Duration, []byte) { close(works) })
	}()
	<-works
	if all, err := WorkOn(everyProcessor(t))(t.Context()); err != nil || all < 50 {
		t.Errorf("a container that works all the time gives %v %v", all, err)
	}
	cancel()
	<-stopped
}

func everyProcessor(t *testing.T) []string {
	t.Helper()
	raw, err := os.ReadFile(workFile)
	if err != nil {
		t.Fatal(err)
	}
	names := slices.Collect(maps.Keys(ticks(string(raw))))
	return slices.DeleteFunc(names, func(name string) bool { return name == "" })
}

func TestAJobKeepsItsNumberOfProcessors(t *testing.T) {
	r := recorder(t, newStage(), 1, 100)
	if rec := record(t, r); rec.Sessions[0].Processors != 2 {
		t.Errorf("a session had %d processors", rec.Sessions[0].Processors)
	}
	r.Each = 1
	if _, err := r.Record(t.Context()); err != nil {
		t.Errorf("a finished job stands in the way: %v", err)
	}
	r.Size.Runs = 2
	if _, err := r.Record(t.Context()); err == nil || !strings.Contains(err.Error(), "had 2 processors each, not 1") {
		t.Errorf("another number of processors gave %v", err)
	}
}

func TestThePressureOfTheLastMinuteIsRead(t *testing.T) {
	if got, err := lastMinute("some avg10=72.30 avg60=77.58 avg300=1.00 total=9\nfull avg10=0.00 avg60=0.00 avg300=0.00 total=0\n"); err != nil || got != 77.58 {
		t.Errorf("%v %v", got, err)
	}
	for _, text := range []string{"", "full avg10=72.30 avg60=77.58 avg300=1.00 total=9", "some avg10=1"} {
		if _, err := lastMinute(text); err == nil {
			t.Errorf("%q was read as a load", text)
		}
	}
	if c := (Computer{BusyPct: 25, LimitPct: mostBusy}); c.Quiet() {
		t.Error("a quarter is no longer quiet")
	}
	if now, err := LookAtComputer(t.Context(), newStage().run); err != nil || now.BusyPct < 0 || now.BusyPct > 100 || now.LimitPct != mostBusy {
		t.Errorf("this computer says %+v %v", now, err)
	}
}

func TestEachKindOfTimeHasItsOwnLimit(t *testing.T) {
	row := func(others, anybody int64, before float64) Row {
		return Row{Timeline: Timeline{WallMS: 1000}, Wait: &Wait{OthersUS: others, AnyUS: anybody}, BusyBefore: &before}
	}
	unknown, unseen := row(0, 0, 0), row(0, 0, 0)
	unknown.Wait, unseen.BusyBefore = nil, nil
	with := func(second Row) Row {
		first := row(0, 0, 0)
		first.Second = []Row{second}
		return first
	}
	for name, c := range map[string]struct {
		row          Row
		model, tools bool
	}{
		"two percent": {row(20_000, 20_000, 24.99), false, false}, "more": {row(20_001, 20_001, 0), true, true}, "behind its own programs": {row(20_000, 900_000, 0), false, false},
		"no measured wait": {unknown, true, true}, "work before": {row(0, 0, 25), false, true}, "nobody looked before": {unseen, false, true},
		"the second session waited": {with(row(20_001, 0, 0)), true, true}, "work before the second session": {with(row(0, 0, 25)), false, true},
	} {
		lost := untimed([]Row{c.row})
		if lost.model[c.row.round()] != c.model || lost.tools[c.row.round()] != c.tools || lost.rounds != 1 {
			t.Errorf("%s: %+v", name, lost)
		}
	}
}

func TestOneBadSessionTakesTheTimesOfItsWholeRound(t *testing.T) {
	rows := []Row{}
	for run := 1; run <= 4; run++ {
		for _, arm := range []string{"none", "tool"} {
			rows = append(rows, Row{Task: "a", Arm: arm, Run: run, Attempt: 1, SameTime: true, Finished: true, Wait: &Wait{}, BusyBefore: new(0.0),
				ModelMS: new(int64(1)), Timeline: Timeline{WallMS: 1000, FirstTextMS: new(int64(1))}, Trace: traced(1000, asks(0), starts(1, 0, 0), writes(5), ends(5))})
		}
	}
	rows[1].Wait.OthersUS = 20_001
	rows[4].BusyBefore = new(25.0)
	rows[6].Wait.OthersUS, rows[7].BusyBefore = 20_001, new(25.0)
	for _, m := range (&Recording{Sessions: rows}).Measures() {
		model, tools := m.Run == 1 || m.Run == 4, m.Run != 2
		if m.ModelTimesLeftOut != model || m.ToolTimesLeftOut != tools {
			t.Errorf("run %d, %s: %t %t", m.Run, m.Arm, m.ModelTimesLeftOut, m.ToolTimesLeftOut)
		}
		for name, one := range map[string]struct {
			value *int64
			gone  bool
		}{
			"total": {m.TotalMS, model}, "model": {m.ModelMS, model}, "first answer": {m.FirstAnswerMS, model}, "waiting": {m.PhaseWaitingMS, model}, "working": {m.PhaseWorkingMS, model},
			"reasoning": {m.ThinkingAtMostMS, model}, "tools": {m.ToolMS, tools}, "phase of tools": {m.PhaseToolMS, tools}, "rest": {m.PhaseRestMS, tools},
		} {
			if (one.value == nil) != one.gone {
				t.Errorf("run %d, %s: the time %q is there: %t", m.Run, m.Arm, name, one.value != nil)
			}
		}
	}
	lost := untimed(rows)
	for _, want := range []string{"all times of 2 of 4 rounds are left out on every side", "the times of commands are left out on every side in 1 of 4 rounds"} {
		if !strings.Contains(lost.String(), want) {
			t.Errorf("%q does not say %q", lost, want)
		}
	}
	for i := range rows {
		rows[i].Wait = nil
	}
	if text := untimed(rows).String(); !strings.Contains(text, "no time is published") {
		t.Errorf("every round lost its times, and the text says %q", text)
	}
}

func TestTheWaitIsWhatWasAddedWhileTheAgentWorked(t *testing.T) {
	s := newStage()
	s.say = func(arm string, _ sandbox.Box) ([]string, int) {
		return []string{waitMark + "full avg10=0.00 avg60=0.00 avg300=0.00 total=999999", goodEnd}, 0
	}
	if rec := record(t, recorder(t, s, 1, 100)); rec.Sessions[0].Wait == nil || *rec.Sessions[0].Wait != (Wait{OthersUS: 3, AnyUS: 407}) {
		t.Errorf("the wait is %+v", rec.Sessions[0].Wait)
	}
	s = newStage()
	s.waits[1] = s.waits[1][:1]
	if rec := record(t, recorder(t, s, 1, 100)); rec.Sessions[0].Wait != nil || !rec.Measures()[0].ModelTimesLeftOut {
		t.Errorf("half a measure gave %+v", rec.Sessions[0].Wait)
	}
}

func TestOnlyTheProgramsOfOthersMakeAContainerWait(t *testing.T) {
	const seconds = 3
	before, after, ended := waits{}, waits{}, false
	command := sayWaits + "waits\nfor n in 1 2 3 4 5 6; do timeout 3 sh -c 'while :; do :; done' & done; wait\necho end\nwaits || :\n"
	code, err := Containers(t.Context(), sandbox.Box{}, command, func(_ time.Duration, raw []byte) {
		if string(raw) == "end" {
			ended = true
			return
		}
		if ended {
			after.hear(raw)
		} else {
			before.hear(raw)
		}
	})
	if err := must(code, err); err != nil {
		t.Fatal(err)
	}
	wait := before.until(after)
	if wait == nil {
		t.Fatalf("no wait: %v %v", before, after)
	}
	if wait.AnyUS < seconds*1_000_000/2 || wait.OthersUS >= wait.AnyUS {
		t.Errorf("six programs on two processors waited %+v", *wait)
	}
	t.Logf("%+v", *wait)
}

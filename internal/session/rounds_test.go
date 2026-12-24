package session

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
	"github.com/versatile-sh/ai-tool-bench/internal/sandbox"
)

const patience = 20 * time.Second

func sideBySide(t *testing.T, s *stage, runs, places int, usd float64) *Recorder {
	t.Helper()
	r := recorder(t, s, runs, usd)
	r.Busy, r.Each = nil, 1
	for i := range places {
		r.Places = append(r.Places, []string{strconv.Itoa(i)})
	}
	r.workOn = func([]string) func(context.Context) (float64, error) { return quiet }
	return r
}

func runOf(box sandbox.Box) string {
	parts := strings.Split(filepath.Base(box.Work), "-")
	return parts[len(parts)-2]
}

func nothing() {}

func TestALongCheckHoldsNobodyBack(t *testing.T) {
	s := newStage()
	later := make(chan struct{})
	s.during = func(kind string, box sandbox.Box) func() {
		switch {
		case kind == "agent" && runOf(box) == "3":
			s.mu.Lock()
			defer s.mu.Unlock()
			select {
			case <-later:
			default:
				close(later)
			}
		case kind == "check" && runOf(box) == "1" && strings.HasPrefix(filepath.Base(box.Work), "t-one-"):
			select {
			case <-later:
			case <-time.After(patience):
				t.Error("the third round waited for a check of the first one")
			}
		}
		return nothing
	}
	if rec := record(t, sideBySide(t, s, 3, 7, 100)); len(rec.Comparable()) != 9 {
		t.Errorf("%d sessions can be compared", len(rec.Comparable()))
	}
}

func TestRoundsNeverShareAProcessor(t *testing.T) {
	s := newStage()
	var mu sync.Mutex
	used, looks, most := map[string]string{}, 0, 0
	s.during = func(kind string, box sandbox.Box) func() {
		if kind == "look" {
			return nothing
		}
		mu.Lock()
		defer mu.Unlock()
		want := 1
		if kind == "seed" {
			want = 3
		}
		if len(box.Processors) != want || slices.ContainsFunc(box.Processors, func(name string) bool { return used[name] != "" }) {
			t.Errorf("%s for %s has the processors %v, in use are %v", kind, box.Work, box.Processors, used)
			return nothing
		}
		for _, name := range box.Processors {
			used[name] = kind + " " + filepath.Base(box.Work)
		}
		most = max(most, len(used))
		return func() {
			mu.Lock()
			defer mu.Unlock()
			for _, name := range box.Processors {
				delete(used, name)
			}
		}
	}
	r := sideBySide(t, s, 12, 8, 100)
	r.workOn = func(names []string) func(context.Context) (float64, error) {
		return func(context.Context) (float64, error) {
			mu.Lock()
			defer mu.Unlock()
			looks++
			for _, name := range names {
				if used[name] != "" {
					t.Errorf("the round looked at processor %s during %s", name, used[name])
				}
			}
			if len(names) != 3 || len(slices.Compact(slices.Sorted(slices.Values(names)))) != 3 {
				t.Errorf("a round of three sessions looked at %v", names)
			}
			return 0, nil
		}
	}
	rec := record(t, r)
	if len(rec.Comparable()) != 36 || looks != 12 {
		t.Errorf("%d sessions after %d looks", len(rec.Comparable()), looks)
	}
	if most < 4 || most > 8 || s.together < 4 {
		t.Errorf("%d containers and %d sessions ran at once on 8 processors", most, s.together)
	}
	for run := 1; run <= 12; run++ {
		order := []int{}
		for _, row := range rec.Sessions {
			if row.Run == run {
				order = append(order, row.StartOrder)
			}
		}
		if slices.Sort(order); !slices.Equal(order, []int{1, 2, 3}) {
			t.Errorf("run %d started in the order %v", run, order)
		}
	}
}

func TestTooFewPlacesAreRefused(t *testing.T) {
	s := newStage()
	if _, err := sideBySide(t, s, 1, 2, 100).Record(t.Context()); err == nil || !strings.Contains(err.Error(), "too few") || len(s.boxes) != 0 {
		t.Errorf("three sides on two places gave %v", err)
	}
}

func TestABusyRoundDoesNotHoldBackAnother(t *testing.T) {
	s := newStage()
	r := sideBySide(t, s, 2, 6, 100)
	var ended atomic.Int32
	done := make(chan struct{})
	r.LookAgain, r.LongestWait = time.Millisecond, time.Hour
	s.during = func(kind string, box sandbox.Box) func() {
		if kind == "check" {
			return func() {
				if ended.Add(1) == 3 {
					close(done)
				}
			}
		}
		return nothing
	}
	r.workOn = func(names []string) func(context.Context) (float64, error) {
		return func(context.Context) (float64, error) {
			select {
			case <-done:
				return 0, nil
			case <-t.Context().Done():
				return 0, t.Context().Err()
			default:
			}
			if slices.Contains(names, "0") {
				return 90, nil
			}
			return 0, nil
		}
	}
	rec := record(t, r)
	if len(rec.Comparable()) != 6 {
		t.Fatalf("%d sessions", len(rec.Comparable()))
	}
	for _, row := range rec.Sessions[:3] {
		if row.Run != rec.Sessions[0].Run || row.StartedBusy {
			t.Errorf("%s run %d ended among the first three", row.Arm, row.Run)
		}
	}
}

func (s *stage) count(kind string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.boxes[kind])
}

func TestRoundsSideBySideNeverPassTheLimit(t *testing.T) {
	const limit = 30
	alone := newStage()
	if _, err := recorder(t, alone, 12, limit).Record(t.Context()); !errors.Is(err, ErrBudget) {
		t.Fatal(err)
	}
	s := newStage()
	r := sideBySide(t, s, 12, 9, limit)
	s.during = func(kind string, _ sandbox.Box) func() {
		if kind == "agent" {
			r.mu.Lock()
			defer r.mu.Unlock()
			if used := r.rec.spent() + float64(r.preparing)*r.Plan.MaxSessionUSD; used > limit {
				t.Errorf("$%v could be used, the limit is $%d", used, limit)
			}
		}
		return nothing
	}
	rec, err := r.Record(t.Context())
	if !errors.Is(err, ErrBudget) || len(rec.Sessions) != len(alone.started) || rec.ReservedUSD != 0 {
		t.Errorf("%d sessions side by side and %d one round after the other, $%v reserved, %v", len(rec.Sessions), len(alone.started), rec.ReservedUSD, err)
	}
	if s.together < 6 {
		t.Errorf("only %d sessions ran together", s.together)
	}
}

func TestOtherRoundsEndWhenOneIsRefused(t *testing.T) {
	for name, c := range map[string]struct {
		lines []string
		err   error
		stop  error
		lost  float64
	}{
		"limit":  {[]string{`{"event":"end","final":{"api_status":429}}`}, nil, ErrLimit, 0},
		"model":  {[]string{`{"event":"answer","model":"old"}`, goodEnd}, nil, ErrModel, 0},
		"engine": {nil, errors.New("no container"), nil, 2.5},
	} {
		t.Run(name, func(t *testing.T) {
			s := newStage()
			r := sideBySide(t, s, 9, 6, 1000)
			engine := r.Engine
			r.Engine = func(ctx context.Context, box sandbox.Box, command string, line func(time.Duration, []byte)) (int, error) {
				if !strings.Contains(command, startLine) || strings.HasPrefix(command, "cd ") {
					return engine(ctx, box, command, line)
				}
				refused := box.Env["ARM"] == "one" && runOf(box) == "1"
				if err := r.waitFor(func() bool {
					ended := 0
					for _, row := range r.rec.Sessions {
						if row.Run == 2 {
							ended++
						}
					}
					return (refused && r.running == 6) || (len(r.failed) > 0 && (runOf(box) != "1" || ended == 3))
				}); err != nil || (refused && c.err != nil) {
					return 0, cmp.Or(err, c.err)
				}
				return engine(ctx, box, command, line)
			}
			s.say = func(arm string, box sandbox.Box) ([]string, int) {
				if arm == "one" && runOf(box) == "1" {
					return c.lines, 0
				}
				return []string{goodEnd}, 0
			}
			rec, err := r.Record(t.Context())
			if err == nil || (c.stop != nil && !errors.Is(err, c.stop)) {
				t.Errorf("it ended with %v", err)
			}
			runs := map[int]int{}
			for _, row := range rec.Comparable() {
				runs[row.Run]++
			}
			if !maps.Equal(runs, map[int]int{2: 3}) || s.count("agent") > 6 || rec.ReservedUSD != c.lost {
				t.Errorf("runs %v can be compared, %d agents started, $%v reserved", runs, s.count("agent"), rec.ReservedUSD)
			}
		})
	}
}

func (r *Recorder) waitFor(ready func() bool) error {
	for since := time.Now(); time.Since(since) < patience; time.Sleep(time.Millisecond) {
		r.mu.Lock()
		now := ready()
		r.mu.Unlock()
		if now {
			time.Sleep(5 * time.Millisecond)
			return nil
		}
	}
	return errors.New("the rounds never came so far")
}

func TestEachLibraryIsPreparedOnce(t *testing.T) {
	s := newStage()
	r := sideBySide(t, s, 2, 9, 1000)
	job := r.Plan.Queue[0]
	r.Plan.Inputs, r.Plan.CheckInputs = map[string]Input{"a": {}, "b": {}, "tool": {}}, []string{"tool"}
	r.Plan.Queue = nil
	for i, repo := range []string{"a", "a", "b", "b"} {
		job.ID, job.Repo = fmt.Sprintf("t%d", i), repo
		r.Plan.Queue = append(r.Plan.Queue, job)
	}
	empty := t.TempDir()
	var mu sync.Mutex
	fetched := map[string]int{}
	r.Fetch = func(_ context.Context, name string, _ result.Input) (string, error) {
		mu.Lock()
		defer mu.Unlock()
		fetched[name]++
		return empty, nil
	}
	if rec := record(t, r); len(rec.Comparable()) != 24 {
		t.Errorf("%d sessions", len(rec.Comparable()))
	}
	if !maps.Equal(fetched, map[string]int{"a": 1, "b": 1, "tool": 1}) || s.count("seed") != 2 {
		t.Errorf("fetched %v and prepared %d times", fetched, s.count("seed"))
	}
	for _, box := range s.boxes["seed"] {
		if len(box.Processors) != len(r.Plan.Arms) {
			t.Errorf("a library was prepared on the processors %v while the other sides waited", box.Processors)
		}
	}
}

func TestAJobCanHaveItsOwnNumberOfRuns(t *testing.T) {
	s := newStage()
	r := recorder(t, s, 1, 1000)
	job := r.Plan.Queue[0]
	job.Prompt = ""
	for i := range 3 {
		job.Requests = append(job.Requests, Wording{ID: strconv.Itoa(i), Style: Styles[i], Text: "do it " + strconv.Itoa(i)})
	}
	r.Plan.Queue = nil
	for _, id := range []string{"a", "b", "c"} {
		job.ID = id
		r.Plan.Queue = append(r.Plan.Queue, job)
	}
	r.Size.RunsOf, r.Plan.Arms[0].Role = map[string]int{"b": 3}, "baseline"
	done := []string{}
	for _, row := range record(t, r).Comparable() {
		if row.StartOrder == 1 {
			done = append(done, row.Task+" "+row.Request.ID)
		}
	}
	if want := []string{"a 0", "b 0", "c 0", "b 1", "b 2"}; !slices.Equal(done, want) {
		t.Errorf("recorded %v, want %v", done, want)
	}
	r.Plan.Sizes = map[string]Size{"all": r.Size}
	if o := r.Plan.Offers()[0]; o.Sessions != 15 || o.PerArm != 5 {
		t.Errorf("the size counts %+v", o)
	}
	if look := r.Plan.Look(r.rec, r.Size, r.Size, nil); look.Expected != 15 || look.Comparable != 15 {
		t.Errorf("the look says %+v", look)
	}
	r.Size.RunsOf["b"] = 4
	if _, err := r.Record(t.Context()); err == nil || !strings.Contains(err.Error(), "4 runs of b") {
		t.Errorf("a run without words of its own gave %v", err)
	}
}

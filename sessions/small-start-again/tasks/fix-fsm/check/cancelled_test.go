//go:build go1.24

package cancelled

import (
	"context"
	"errors"
	"testing"

	"github.com/looplab/fsm"
)

func machine(callbacks fsm.Callbacks) *fsm.FSM {
	return fsm.NewFSM("start", fsm.Events{{Name: "run", Src: []string{"start"}, Dst: "end"}, {Name: "back", Src: []string{"end"}, Dst: "start"}}, callbacks)
}

func over() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx
}

func runs(t *testing.T, f *fsm.FSM) {
	t.Helper()
	if err := f.Event(context.Background(), "run"); err != nil {
		t.Errorf("the next event fails: %v", err)
	}
	if f.Current() != "end" {
		t.Errorf("the state is %s", f.Current())
	}
}

func TestNextEventWorks(t *testing.T) {
	f := machine(nil)
	for range 3 {
		_ = f.Event(over(), "run")
	}
	runs(t, f)
	_ = f.Event(over(), "back")
	if err := f.Event(context.Background(), "back"); err != nil || f.Current() != "start" {
		t.Errorf("the way back: %v, %s", err, f.Current())
	}
}

func TestStateAndErrorStay(t *testing.T) {
	entered := false
	f := machine(fsm.Callbacks{"enter_end": func(context.Context, *fsm.Event) { entered = true }})
	if err := f.Event(over(), "run"); !errors.Is(err, context.Canceled) {
		t.Errorf("the error is %v", err)
	}
	if f.Current() != "start" || entered {
		t.Errorf("the state is %s, and the callback ran: %v", f.Current(), entered)
	}
}

func TestContextThatEndsInACallback(t *testing.T) {
	for _, name := range []string{"before_run", "leave_start"} {
		ctx, cancel := context.WithCancel(context.Background())
		f := machine(fsm.Callbacks{name: func(context.Context, *fsm.Event) { cancel() }})
		if err := f.Event(ctx, "run"); !errors.Is(err, context.Canceled) || f.Current() != "start" {
			t.Errorf("%s: %v, %s", name, err, f.Current())
		}
		runs(t, f)
	}
}

func TestRunningChangeStillBlocks(t *testing.T) {
	f := machine(fsm.Callbacks{"leave_start": func(_ context.Context, e *fsm.Event) { e.Async() }})
	if err := f.Event(context.Background(), "run"); !errors.As(err, &fsm.AsyncError{}) {
		t.Fatalf("the event gives %v", err)
	}
	if err := f.Event(context.Background(), "run"); !errors.As(err, &fsm.InTransitionError{}) {
		t.Errorf("a second event during the change gives %v", err)
	}
	if err := f.Transition(); err != nil || f.Current() != "end" {
		t.Errorf("the end of the change: %v, %s", err, f.Current())
	}
}

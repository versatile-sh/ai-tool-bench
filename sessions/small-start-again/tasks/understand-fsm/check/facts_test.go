//go:build go1.24

package facts

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"testing"

	"github.com/looplab/fsm"
	"github.com/looplab/fsm/hiddencheck/hidden"
)

func says(t *testing.T, what, pattern string) {
	t.Helper()
	if !regexp.MustCompile("(?is)" + pattern).MatchString(strings.NewReplacer("*", "", "’", "'").Replace(hidden.Reply(t))) {
		t.Errorf("nothing says %s", what)
	}
}

func TestCallbacksThatRun(t *testing.T) {
	var ran []string
	note := func(name string) fsm.Callback {
		return func(context.Context, *fsm.Event) { ran = append(ran, name) }
	}
	all := fsm.Callbacks{}
	for _, name := range []string{"before_ping", "before_event", "leave_open", "leave_state", "enter_open", "enter_state", "after_ping", "after_event"} {
		all[name] = note(name)
	}
	f := fsm.NewFSM("open", fsm.Events{{Name: "ping", Src: []string{"open"}, Dst: "open"}}, all)
	err := f.Event(context.Background(), "ping")
	if got := strings.Join(ran, " "); got != "before_ping before_event after_ping after_event" || !errors.As(err, &fsm.NoTransitionError{}) {
		t.Fatalf("the question has another answer now: %s, %v", got, err)
	}
	says(t, "that the callbacks for entering do not run", `\b(enter|leave)\w*[^\n]{0,120}\b(not|n't|never|skip\w*|no)\b|\b(not|n't|never|no|skip\w*|only|just|neither)\b[^\n]{0,120}\b(enter|leave|before)`)
}

func TestWhatEventReturns(t *testing.T) {
	says(t, "that Event returns an error", `NoTransition|no transition`)
}

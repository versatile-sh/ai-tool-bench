//go:build go1.24

package status

import (
	"errors"
	"strings"
	"testing"

	"github.com/alitto/pond/v2"
)

func is(t *testing.T, p pond.Pool, want string) {
	t.Helper()
	if got := pond.StatusLine(p); got != want {
		t.Errorf("the line is %q and not %q", got, want)
	}
}

func TestAPoolAtWork(t *testing.T) {
	p, started, end := pond.NewPool(2), make(chan bool), make(chan bool)
	for range 2 {
		p.Submit(func() { started <- true; <-end })
	}
	<-started
	<-started
	for range 3 {
		p.Submit(func() {})
	}
	is(t, p, "busy=2/2 queue=3 bad=0")
	close(end)
	p.StopAndWait()
}

func TestATaskThatFailed(t *testing.T) {
	p := pond.NewPool(4)
	p.SubmitErr(func() error { return errors.New("no") })
	p.Submit(func() {})
	p.StopAndWait()
	is(t, p, "busy=0/4 queue=0 bad=1")
}

func ends(t *testing.T, tasks int) {
	t.Helper()
	p := pond.NewPool(8)
	for range tasks {
		p.Submit(func() {})
	}
	p.StopAndWait()
	if line := pond.StatusLine(p); !strings.Contains(line, "8") || !strings.HasSuffix(line, "0") {
		t.Errorf("after %d tasks that went well the line is %q", tasks, line)
	}
}

func TestTasksThatWentWellAreNotBad(t *testing.T) {
	ends(t, 5)
}

func TestAStoppedPool(t *testing.T) {
	ends(t, 0)
}

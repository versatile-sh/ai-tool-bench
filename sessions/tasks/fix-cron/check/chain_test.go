//go:build go1.24

package chain

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/robfig/cron/v3"
)

const patience = time.Minute

type notes struct {
	sync.Mutex
	info, errors []string
	details      string
}

func (n *notes) Info(text string, _ ...any) {
	n.Lock()
	defer n.Unlock()
	n.info = append(n.info, text)
}

func (n *notes) Error(err error, text string, more ...any) {
	n.Lock()
	defer n.Unlock()
	n.errors = append(n.errors, text+": "+err.Error())
	n.details += fmt.Sprint(more...)
}

func (n *notes) have(list *[]string, text string) (lines int) {
	n.Lock()
	defer n.Unlock()
	for _, line := range *list {
		if strings.Contains(line, text) {
			lines++
		}
	}
	return lines
}

func wrapped(log cron.Logger) cron.Chain {
	return cron.NewChain(cron.Recover(log), cron.SkipIfStillRunning(log))
}

func until(t *testing.T, event <-chan struct{}, what string) {
	t.Helper()
	select {
	case <-event:
	case <-time.After(patience):
		t.Fatal(what)
	}
}

func finish(t *testing.T, run func()) {
	t.Helper()
	ended := make(chan struct{})
	go func() {
		defer close(ended)
		run()
	}()
	until(t, ended, "the run does not end")
}

type slow struct {
	cron.Job
	panics           int
	started, release chan struct{}
}

func slowIn(chain cron.Chain, panics int) *slow {
	s := &slow{panics: panics, started: make(chan struct{}, 100), release: make(chan struct{})}
	s.Job = chain.Then(cron.FuncJob(func() {
		if s.panics > 0 {
			s.panics--
			panic("boom")
		}
		s.started <- struct{}{}
		<-s.release
	}))
	return s
}

func (s *slow) begin(t *testing.T) (ended chan struct{}) {
	t.Helper()
	ended = make(chan struct{})
	go func() {
		defer close(ended)
		s.Run()
	}()
	select {
	case <-s.started:
	case <-ended:
		t.Fatal("the run is skipped although nothing is running")
	case <-time.After(patience):
		t.Fatal("the run does not start")
	}
	return ended
}

func (s *slow) end(t *testing.T, ended chan struct{}) {
	t.Helper()
	s.release <- struct{}{}
	until(t, ended, "the run does not end")
}

func (s *slow) mustSkip(t *testing.T) {
	t.Helper()
	returned := make(chan struct{})
	go func() {
		defer close(returned)
		s.Run()
	}()
	select {
	case <-s.started:
		t.Fatal("two runs go at the same time")
	case <-returned:
	case <-time.After(patience):
		t.Fatal("a run neither starts nor is skipped while another one goes")
	}
}

func TestRunsAgain(t *testing.T) {
	log := &notes{}
	c := cron.New(cron.WithChain(cron.Recover(log), cron.SkipIfStillRunning(log)))
	runs := 0
	id, err := c.AddFunc("@every 1h", func() {
		var none *notes
		switch runs++; runs % 4 {
		case 1:
			panic("boom")
		case 2:
			none.info = nil
		case 3:
			panic(errors.New("boom"))
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	for want := 1; want <= 9; want++ {
		finish(t, c.Entry(id).WrappedJob.Run)
		if runs != want {
			t.Fatalf("run %d does not start, the log says %q", want, log.info)
		}
	}
}

func TestStillSkips(t *testing.T) {
	log := &notes{}
	job := slowIn(wrapped(log), 0)
	for range 2 {
		ended := job.begin(t)
		before := log.have(&log.info, "skip")
		job.mustSkip(t)
		job.mustSkip(t)
		if now := log.have(&log.info, "skip"); now != before+2 {
			t.Errorf("two skipped runs give %d lines in the log", now-before)
		}
		job.end(t, ended)
	}
}

func jobThatPanics() { panic("boom") }

func TestPanicIsReported(t *testing.T) {
	outside, inside := &notes{}, &notes{}
	job := cron.NewChain(cron.Recover(outside), cron.SkipIfStillRunning(inside)).Then(cron.FuncJob(jobThatPanics))
	for runs := 1; runs <= 3; runs++ {
		finish(t, job.Run)
		if outside.have(&outside.errors, "boom") != runs {
			t.Errorf("after %d panics the log has %q", runs, outside.errors)
		}
	}
	if !strings.Contains(outside.details, "jobThatPanics") {
		t.Errorf("the stack in the log does not show the function that has panicked: %s", outside.details)
	}
}

func TestPanicWithoutRecover(t *testing.T) {
	want := errors.New("boom")
	job := cron.NewChain(cron.SkipIfStillRunning(&notes{})).Then(cron.FuncJob(func() { panic(want) }))
	for range 2 {
		finish(t, func() {
			defer func() {
				if got := recover(); got != want {
					t.Errorf("the job panics with %#v, and the caller gets %#v", want, got)
				}
			}()
			job.Run()
		})
	}
}

func TestSkippedDuringARunThatPanics(t *testing.T) {
	log, started, release, runs := &notes{}, make(chan struct{}, 9), make(chan struct{}), 0
	job := wrapped(log).Then(cron.FuncJob(func() {
		runs++
		started <- struct{}{}
		<-release
		if runs == 1 {
			panic("boom")
		}
	}))
	ended := make(chan struct{})
	go func() {
		defer close(ended)
		job.Run()
	}()
	until(t, started, "the first run does not start")
	finish(t, job.Run)
	close(release)
	until(t, ended, "the first run does not end")
	finish(t, job.Run)
	if skips := log.have(&log.info, "skip"); runs != 2 || skips != 1 {
		t.Errorf("a run that panics, one run meanwhile and one run afterwards give %d starts and %d skipped runs, and not 2 and 1", runs, skips)
	}
}

func TestOneAtATime(t *testing.T) {
	job := slowIn(wrapped(&notes{}), 3)
	for range 3 {
		finish(t, job.Run)
	}
	for range 2 {
		ended := job.begin(t)
		job.mustSkip(t)
		job.mustSkip(t)
		job.end(t, ended)
	}
}

func TestOtherJobs(t *testing.T) {
	chain := wrapped(&notes{})
	slowIn(chain, 0).begin(t)
	slowIn(chain, 0).begin(t)
}

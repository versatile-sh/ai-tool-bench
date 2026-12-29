//go:build go1.24

package facts

import (
	"errors"
	"regexp"
	"strings"
	"testing"

	"github.com/alitto/pond/v2"
	"github.com/alitto/pond/v2/hiddencheck/hidden"
)

func says(t *testing.T, what, pattern string) {
	t.Helper()
	if !regexp.MustCompile("(?is)" + pattern).MatchString(strings.NewReplacer("*", "", "’", "'").Replace(hidden.Reply(t))) {
		t.Errorf("nothing says %s", what)
	}
}

func TestTheProgramGoesOn(t *testing.T) {
	pool := pond.NewPool(1)
	if err := pool.Go(func() { panic("broken") }); err != nil {
		t.Fatalf("the question has another answer now: %v", err)
	}
	if err := pool.Submit(func() { panic("broken") }).Wait(); !errors.Is(err, pond.ErrPanic) {
		t.Fatalf("the question has another answer now: %v", err)
	}
	if pool.StopAndWait(); pool.FailedTasks() != 2 {
		t.Fatalf("the question has another answer now: %d tasks failed", pool.FailedTasks())
	}
	says(t, "that the panic is caught", `\b(recover\w*|surviv\w*|catch\w*|caught|swallow\w*|captur\w*|intercept\w*|(not|n't|never|no) (\w+ ){0,3}(crash\w*|die|stop|end|kill\w*)|keeps? running|goes on|keeps? going)\b`)
}

func TestHowToSeeIt(t *testing.T) {
	says(t, "how to see that it happened", `FailedTasks|\bSubmit\w*\b[^$]{0,200}\bWait|\bWait\w*\b[^$]{0,200}\bSubmit|\brecover\w*\b[^\n]{0,80}\b(yourself|own|inside|in your|in the (task|func))|WithoutPanicRecovery`)
}

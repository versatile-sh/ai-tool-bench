//go:build go1.24

package facts

import (
	"regexp"
	"strings"
	"testing"
	"time"

	"go.uber.org/ratelimit"
	"go.uber.org/ratelimit/hiddencheck/hidden"
)

func says(t *testing.T, what, pattern string) {
	t.Helper()
	if !regexp.MustCompile("(?is)" + pattern).MatchString(strings.NewReplacer("*", "", "’", "'").Replace(hidden.Reply(t))) {
		t.Errorf("nothing says %s", what)
	}
}

type played struct{ now time.Time }

func (c *played) Now() time.Time        { return c.now }
func (c *played) Sleep(d time.Duration) { c.now = c.now.Add(d) }

func burst(more ...ratelimit.Option) (n int) {
	clock := &played{now: time.Unix(1_000_000, 0)}
	limit := ratelimit.New(100, append(more, ratelimit.WithClock(clock))...)
	limit.Take()
	clock.Sleep(time.Minute)
	for {
		before := clock.now
		if limit.Take(); clock.now != before {
			return n
		}
		n++
	}
}

func TestCallsAtOnce(t *testing.T) {
	if n := burst(); n != 11 {
		t.Fatalf("the question has another answer now: %d calls", n)
	}
	says(t, "that eleven calls come at once", `\b(11|eleven|12th|twelfth)\b|\b(10|ten)\b[^\n]{0,60}(\+ ?1\b|\bplus|\bone more|\band (the )?(one|1|first|current|next))|\bslack ?\+ ?1\b`)
}

func TestHowToTurnItOff(t *testing.T) {
	if n := burst(ratelimit.WithoutSlack); n != 1 {
		t.Fatalf("the question has another answer now: %d calls", n)
	}
	says(t, "how to turn the burst off", `WithoutSlack|WithSlack\(0\)`)
}

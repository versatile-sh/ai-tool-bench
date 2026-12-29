//go:build go1.24

package pauses

import (
	"testing"
	"time"

	"go.uber.org/ratelimit"
)

type played struct{ now time.Time }

func (c *played) Now() time.Time        { return c.now }
func (c *played) Sleep(d time.Duration) { c.now = c.now.Add(d) }

func limiter(rate int, more ...ratelimit.Option) (*played, ratelimit.Limiter) {
	clock := &played{now: time.Unix(1_000_000, 0)}
	return clock, ratelimit.New(rate, append(more, ratelimit.WithClock(clock))...)
}

func callsInAMinute(rate, burst int, pause time.Duration, more ...ratelimit.Option) (n int) {
	clock, limit := limiter(rate, more...)
	end := clock.now.Add(time.Minute)
	for {
		for range burst {
			if limit.Take(); clock.now.After(end) {
				return n
			}
			n++
		}
		clock.Sleep(pause)
	}
}

func atOnce(clock *played, limit ratelimit.Limiter) (n int) {
	for {
		before := clock.now
		if limit.Take(); clock.now != before {
			return n
		}
		n++
	}
}

func TestPausesDoNotRaiseTheRate(t *testing.T) {
	for _, one := range []struct {
		rate, slack, burst int
		pause              time.Duration
	}{{1, 1, 2, 1500 * time.Millisecond}, {10, 1, 2, 150 * time.Millisecond}, {1, 3, 4, 3500 * time.Millisecond}, {100, 10, 11, 105 * time.Millisecond}} {
		got := callsInAMinute(one.rate, one.burst, one.pause, ratelimit.WithSlack(one.slack))
		if most := 60*one.rate + one.slack + 1; got > most || got < most*9/10 {
			t.Errorf("rate %d, slack %d, %d calls and then %v: %d calls in a minute, and at most %d are right", one.rate, one.slack, one.burst, one.pause, got, most)
		}
	}
}

func TestFullSlackAfterALongPause(t *testing.T) {
	for _, slack := range []int{1, 5, 10} {
		clock, limit := limiter(100, ratelimit.WithSlack(slack))
		limit.Take()
		clock.Sleep(time.Hour)
		if got := atOnce(clock, limit); got != slack+1 {
			t.Errorf("slack %d: %d calls at once after an hour, not %d", slack, got, slack+1)
		}
	}
}

func TestNoSlackStaysStrict(t *testing.T) {
	clock, limit := limiter(100, ratelimit.WithoutSlack)
	limit.Take()
	clock.Sleep(time.Second)
	if got := atOnce(clock, limit); got != 1 {
		t.Errorf("without slack %d calls come at once after a second", got)
	}
}

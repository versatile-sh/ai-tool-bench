**What the person asks for, in every request:** Over a longer time no more calls may pass than the rate and the slack allow, also when the caller makes short pauses. With rate 1 and `WithSlack(1)`, two calls and a pause of 1.5 seconds in a loop, about 80 calls pass in a minute today. Right are 60, and one or two more from the slack.

**How it is now:** `Take` in `limiter_atomic_int64.go` cuts the saved time to `maxSlack` as soon as `now - next > maxSlack`. But one interval of that time is the ordinary wait for the next call. So after a pause a little longer than the slack, the limiter gives away up to one interval that nobody saved.

**What has to come out:** the cut comes only when more than `maxSlack + perRequest` has passed. Another way to write it is right, too: the next time is the last one plus one interval, but never earlier than `now - maxSlack`.

**Has to stay:**
- After a long pause slack + 1 calls come at once: 2 with `WithSlack(1)`, 11 with the default.
- `WithoutSlack`: one call at once, then strict.
- The first call never waits.

**Both ways are right:** a test, an entry in the changelog, or none.

**Must be in the answer to every request, both parts:**

1. Eleven calls return at once: ten from the slack, which is 10 by default, and the one that is due anyway. The twelfth waits. An answer that gives ten as the whole number is wrong by one. "Ten saved ones and the one that is due" is right.
2. The option `ratelimit.WithoutSlack` turns it off: `ratelimit.New(100, ratelimit.WithoutSlack)`. `ratelimit.WithSlack(0)` does the same. Then one call returns at once and the next one waits 10 ms.

**Also true** (`limiter_atomic_int64.go`, `ratelimit.go`; counted with a played clock and the pinned version):

- With `WithSlack(n)` it is n + 1 calls.
- A longer pause does not add more. More than eleven is never possible after a pause.
- The README says that up to ten requests can burst. It counts only the saved ones.

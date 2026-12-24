**Must be in the answer to every request:** 45 seconds. For request 3 also: no, 2 minutes are too long.

**Also true** (the page of `TpsBudget`):

- The `ttl` must be between 1 and 45 seconds. Outside of that `new` panics.
- `retry_percent` must be between 0 and 1000, so 0.2 is fine. `min_per_sec` has no limit on the page.
- The original page has 60 seconds.

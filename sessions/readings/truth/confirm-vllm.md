**Must be in the answer to every request:** 2 panels use milliseconds.

**Wrong, although it looks right:** 3 or more. The panel `p99 Latency` has the unit `s`, not `ms`.

**Also true** (the dashboard):

- The two are the stat panels `p50 Latency` and `p90 Latency`.
- Their queries read `vllm:e2e_request_latency_seconds_bucket`, a metric in seconds, and do not multiply by 1000. So their `ms` unit looks wrong.
- `p99 Latency` uses the same metric with the unit `s`.
- Without the row headers there are 14 panels.
- The other units are `req/s` on two panels and `cps` on nine.

---
name: pool-status-log-line
description: "Planned once-a-minute pool status log, its exact required format, and why no code yet"
metadata:
  node_type: memory
  type: project
  originSessionId: d8422f9e-ba47-4b97-85e4-f5d57c62d393
  modified: 2026-12-29T10:24:01.370Z
---

The user wants the pool's state logged every minute. Their log search understands exactly one form:

`busy=2/8 queue=5 bad=1`

This means 2 of 8 workers running, 5 tasks waiting, 1 failed.

**Why:** any other shape (extra fields, different names or order) won't be understood by the log search.

**How to apply:** emit exactly that form. As of 2026-12-29 the user asked for no code yet, because they have to clean up the old log lines first.

Mapping discussed: busy = `RunningWorkers()`/`MaxConcurrency()`, queue = `WaitingTasks()`, bad = `FailedTasks()` (includes recovered panics; total since pool creation). All are safe to read while tasks run, checked by reading `pool.go`, not with the race detector. The values aren't one atomic snapshot, and busy can exceed the limit briefly after a `Resize` shrink.

Open point, not discussed: `MaxConcurrency()` is `math.MaxInt` for an unlimited pool.

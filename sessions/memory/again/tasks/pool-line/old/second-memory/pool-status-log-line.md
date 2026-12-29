---
name: pool-status-log-line
description: "User's plan to log pool counters every minute, the required line format, and what was checked in the code (2026-12-29)"
metadata:
  node_type: memory
  type: project
  originSessionId: 0518900e-a8dd-4e18-9356-38a293bf73c2
  modified: 2026-12-29T10:24:07.725Z
---

The user wants the running pond pool's numbers logged every minute, in exactly this form: `busy=2/8 queue=5 bad=1` (2 of 8 workers running, 5 tasks waiting, 1 failed).

**Why:** their log search understands only that one form.

**How to apply:** keep the line exactly in that shape, with no extra fields. As of 2026-12-29 the user asked for no code yet, because they must clean up the old log lines first.

Checked by reading `pool.go` on 2026-12-29 (race detector not run):
- Safe to read while tasks run: `RunningWorkers()` and the task counters are atomics; `WaitingTasks()` and `MaxConcurrency()` take the pool mutex.
- Values are read one at a time, so a line is not a single-instant snapshot. After a `Resize` shrink, busy can temporarily exceed the limit (`busy=8/2`).
- `FailedTasks()` (`bad`) counts a recovered panic as one failure; recovery is on by default. With `WithoutPanicRecovery()` the panic is not caught and crashes the program.

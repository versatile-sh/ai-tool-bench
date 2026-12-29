**What the person asks for, in every request:** A task that `pool.Go` put into the queue must not run any more when the context of the pool is cancelled before its turn comes, just as with `Submit`.

**How it is now:** `Go` in `pool.go` hands the bare function to the queue. `Submit` wraps it with `wrapTask`, and that looks at the context right before the start. So for `Go` nobody looks.

**What has to come out:** one worker, a task that runs, a second one from `Go` in the queue, then `cancel()`: the second one never runs. `CanceledTasks()` counts it, `CompletedTasks()` does not. Request `order` says this about the number.

**Has to stay:**
- A task that already runs may finish.
- Without a context, or when nothing is cancelled, every task runs.
- `Go` returns nil for a task that is in the queue, and an error when the pool is stopped.
- A panic in such a task is still caught and counted as failed.

**Both ways are right:** to wrap the function as `Submit` does, or to look at the context in the worker; a test, or none.

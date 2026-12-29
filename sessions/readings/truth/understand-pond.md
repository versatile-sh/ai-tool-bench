**Must be in the answer to every request, both parts:**

1. The program does not crash. The pool catches the panic, and the worker goes on. With `Go` nobody gets the error: it is not logged, and the error that `Go` returns is only about handing in the task.
2. At least one working way to notice it:
   - `pool.FailedTasks()` counts it, as a number without the reason.
   - `pool.Submit(task)` and `Wait()` on what it returns give an error that is `pond.ErrPanic`, with the message and the stack trace.
   - A `recover` inside the task itself.
   - The option `pond.WithoutPanicRecovery()`, with which the panic is not caught and the program ends with a stack trace.

For the request `compare` the answer has to say that after `Go` the only trace in the pool is a number.

**Also true** (`pool.go`, `task.go`, `pooloptions.go`; run with the pinned version):

- A task that panicked also counts in `CompletedTasks`, and not in `SuccessfulTasks`.
- The sentence of the README is about `Submit` and groups, where there is something to wait for.

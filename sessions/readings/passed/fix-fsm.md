**What the person asks for, in every request:** When an event ends because its context was cancelled or its time was over, the machine has to take the next event as usual.

**How it is now:** `Event` in `fsm.go` stores the change in `f.transition`. The function that does the change goes back at once when `ctx.Err()` is set, and leaves `f.transition` as it is. From then on every event gives `InTransitionError`.

**What has to come out:** after a cancelled event `Event(context.Background(), "run")` goes to the next state without an error.

**Has to stay:**
- The cancelled event itself gives the error of the context, the state does not change, and the callbacks for the new state do not run.
- A change that a callback made asynchronous with `e.Async()` still blocks other events until `Transition()`.

**Plain without being said:** the same when the context ends while a callback `before_` or `leave_` runs.

**Both ways are right:** where the change is cleared, as long as the lock for the state is held; a test, or none.

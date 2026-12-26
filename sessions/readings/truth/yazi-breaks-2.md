**Must be in the answer to every request:** `process_open`, `custom` and the two actors that call them.

1. `Scheduler.process_open` (line 224) and `Scheduler.custom` (line 245) call `self.process.submit`.
2. `act` of `ProcessOpen` calls `process_open`; `act` of `Spawn` calls `custom`.

An answer that lists other calls of a method called `submit` is wrong: the other task pools have their own.

**Also true:**

- `custom` only reaches it for the process pool.

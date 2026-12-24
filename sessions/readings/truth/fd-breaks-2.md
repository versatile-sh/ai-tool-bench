**Must be in the answer to every request:** three functions, all in `src/walk.rs`.

1. `WorkerState::spawn_senders` asks `is_printing`.
2. `WorkerState::scan` asks `is_printing`, and it also calls `spawn_senders`.
3. The free function `scan` calls `WorkerState::scan`.

It must be clear that there are two functions with the name `scan`: the method of `WorkerState` and the free one above it. Request 2 asks for the type because of that. An answer that leaves one of the three out is wrong. An answer that also names a function as a caller that does not call it is wrong. A function one level further up, or a test, may be named as long as the answer says what it is.

**Also true:**

- The places are lines 578 (`spawn_senders`, in the closure that runs for each entry), 606 (`WorkerState::scan`), 628 (it calls `spawn_senders`) and 714 (the free `scan`).
- One level more: `run` in `src/main.rs` (line 118) calls the free `scan`, and `main` calls `run`.
- `is_printing` is true when there is no command (`self.command.is_none()`). It is in `src/config.rs`, line 137.
- Both places use it only for the colours: `spawn_senders` prepares the style of an entry, `scan` sets the handler for Ctrl-C. Neither of them decides whether a result is printed. That happens in `WorkerState::receive`, which looks at `config.command` itself.

**Must be in the answer to every request:** the two functions between them, in this order.

1. `WorkerState::receive` in `src/walk.rs`
2. `job` in `src/exec/job.rs`

So the whole way is `WorkerState::scan`, `WorkerState::receive`, `job`, `CommandSet::execute`. The first and the last one may be left out, because the person knows them. An answer that leaves out `receive` or `job`, or puts them in the wrong order, is wrong. An answer that puts a function into the way that is not on it is wrong.

**Also true:**

- `scan` starts `receive` in a thread (`src/walk.rs`, line 625). `receive` starts one `job` for each thread (line 423). `job` calls `cmd.execute` for each result (`src/exec/job.rs`, line 33).
- `spawn_senders` is called by `scan` too. It finds the files and sends them through a channel to `receive`. It does not call `receive`.
- `execute` makes the commands and gives them to `execute_commands`.
- Before `WorkerState::scan` come `main`, `run` and the free function `scan`.

**Wrong way:** `batch` and `CommandSet::execute_batch` are the way for `--exec-batch`. The person does not want that one.

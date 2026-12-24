**Must be in the answer to every request:** three functions.

1. `CommandBuilder::push` calls `finish`.
2. `CommandSet::execute_batch` calls `finish`, and it is also the one that calls `push`.
3. `batch` in `src/exec/job.rs` calls `execute_batch`.

The lines of the calls and what has to change in each function may be left out. An answer that leaves one of the three out is wrong. An answer that also names a function as a caller that does not call it is wrong. A function one level further up, or a test, may be named as long as the answer says what it is.

**Also true** (`src/exec/mod.rs`, `src/exec/job.rs`):

- `push` calls `finish` twice (lines 175 and 183), `execute_batch` once (line 111). `execute_batch` calls `push` in line 104.
- `batch` calls `execute_batch` in line 62. It only passes on an `ExitCode`, so it needs no change when `finish` returns another type.
- One level more: `WorkerState::receive` in `src/walk.rs` (line 412) calls `batch`. Above it are `WorkerState::scan`, the function `scan`, `run` and `main`.
- `CommandBuilder` keeps the exit code in a field and has a method `exit_code` for it. `finish` returns `io::Result<()>`.

**Looks like it, but is not:** `finish` in `src/regex_helper.rs` belongs to `UppercaseVisitor` and is another function. `job` and `CommandSet::execute` do not reach `CommandBuilder::finish`.

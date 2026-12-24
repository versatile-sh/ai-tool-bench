**Must be in the answer to every request:** two functions.

1. `main` in `src/main.rs`.
2. `WorkerState::scan` in `src/walk.rs`, in the handler for the second Ctrl-C.

"The Ctrl-C handler in `walk.rs`" is enough for the second one. An answer that names only `main` is wrong. An answer that also names a function as a caller that does not call it is wrong. A function one level further up, or a test, may be named as long as the answer says what it is.

Request 1 asks where it is called. So for that request the place of each call is enough: the file with the line, or with the code of the call. The name of the function may be missing there.

**Also true:**

- `main` calls it twice: line 72 with the exit code of the run, line 78 with `ExitCode::GeneralError` after an error. In `walk.rs` it is line 615, `ExitCode::KilledBySigint.exit()`.
- `ExitCode::exit` is in `src/exit_codes.rs`, line 31. It calls `process::exit` of the standard library in line 42. After Ctrl-C it can end the process with the signal instead.
- The call in `scan` stands in a closure that `ctrlc::set_handler` gets. The closure is only set when there are colours and the results are printed.

**Looks like it, but is not:** `process::exit` is the function of the standard library. The function `run` only returns an `ExitCode`.

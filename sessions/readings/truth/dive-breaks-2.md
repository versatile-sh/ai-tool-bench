**Must be in the answer to every request:** two methods of `LineUI`, both in `cmd/dive/cli/internal/ui/line_ui.go`.

1. `Handle` calls `writeToStderr`. It is the only direct caller.
2. `Teardown` calls `Handle`.

An answer that leaves one of them out is wrong. An answer that also names a function as a caller that does not call it is wrong. A function one level further up, or a test, may be named as long as the answer says what it is.

**Two readings:** `Handle` belongs to an interface, `clio.UI`. The event loop of the library `clio` calls it from outside this repository. An answer may say this or leave it out. `Teardown` has to be there in any case, because it is the only caller in this repository outside the tests.

**Also true:**

- `Handle` calls it twice: in line 100 for a task that has started, and in line 120 before the report. `Teardown` calls `Handle` in line 143 for the events that are still waiting, and it ignores the error.
- `Handle` returns an error already, so it can pass one on. `writeToStderr` prints nothing when the output is quiet or when the program runs with `-v`.
- Some tests in `explore_test.go` and `progress_ui_test.go` call `Handle`. Request 1 does not want tests.

**Looks like it, but is not:** the methods `Handle` and `Teardown` of `NoUI` and of `progressUI` are other methods. `writeToStdout` is another function too.

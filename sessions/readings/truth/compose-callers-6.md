**Must be in the answer to every request:** every function outside the tests that calls `GetWriter` in `pkg/utils/writer.go`.

1. `Service.Rebuild` in `internal/devwatch/watch.go`, line 729.
2. `Service.AttachContainer` in `internal/logstream/attach.go`, line 82, 91.
3. `DoLogContainer` in `internal/logstream/logs.go`, line 318.
4. `composeService.runHook` in `pkg/compose/hook.go`, line 89.
5. `streamPreStartLogs` in `pkg/compose/pre_start.go`, line 509.

An answer that leaves out one of them is wrong: somebody who changes the function would miss a place. An answer that names a function as a caller that does not call it, for example one that calls another function with the same name, is wrong too.

**Also true:**

- Tests call it too, for example `TestSplitWriter`. Naming them is right if the answer says that they are tests.

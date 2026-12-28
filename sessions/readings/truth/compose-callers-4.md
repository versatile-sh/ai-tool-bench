**Must be in the answer to every request:** every function outside the tests that calls `InServices` in `internal/naming/filters.go`.

1. `Service.Images` in `internal/images/images.go`, line 115.
2. `Service.Ps` in `internal/inspect/ps.go`, line 45.
3. `Service.Top` in `internal/inspect/top.go`, line 38.
4. `Service.Volumes` in `internal/inspect/volumes.go`, line 40.
5. `Service.selectLogsContainers` in `internal/logstream/logs.go`, line 111.

An answer that leaves out one of them is wrong: somebody who changes the function would miss a place. An answer that names a function as a caller that does not call it, for example one that calls another function with the same name, is wrong too.

**Also true:**

- Tests call it too, for example `TestInServices`. Naming them is right if the answer says that they are tests.

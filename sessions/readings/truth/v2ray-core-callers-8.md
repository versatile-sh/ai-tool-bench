**Must be in the answer to every request:** every function outside the tests that calls `RegisterHandler` in `common/log/log.go`.

1. `New` in `app/log/log.go`, line 30.
2. `init` in `common/log/logger.go`, line 151.
3. `main` in `infra/control/main/main.go`, line 22.

An answer that leaves out one of them is wrong: somebody who changes the function would miss a place. An answer that names a function as a caller that does not call it, for example one that calls another function with the same name, is wrong too.

**Also true:**

- Tests call it too, for example `TestLogRecord`. Naming them is right if the answer says that they are tests.

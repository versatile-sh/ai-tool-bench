**Must be in the answer to every request:** `executeNode` and `runNode` of `planExecutor`.

1. `executeNode` calls `execRenameContainer` (`pkg/compose/executor.go`, line 693).
2. `runNode` calls `executeNode` (line 539).

An answer that names a direct caller of the rename of the Docker API instead is wrong.

**Also true:**

- It happens for the operation "rename container" of a plan, for example when a container is recreated.
- Tests reach it too, for example `TestExecRenameContainer_RefreshesLiveViewName`. Naming them is right if the answer says that they are tests.

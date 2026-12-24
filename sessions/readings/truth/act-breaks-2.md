**Must be in the answer to every request:** two methods of `RunContext`, both in `pkg/runner/run_context.go`.

1. `checkWorkflowContainerVolumes` calls `checkWorkflowVolumes`. It is the only direct caller.
2. `startJobContainer` calls `checkWorkflowContainerVolumes`.

The names of the check and of its caller differ by one word, so it must be clear which one is meant. An answer that leaves one of them out is wrong. An answer that also names a function as a caller that does not call it is wrong. A function one level further up, or a test, may be named as long as the answer says what it is.

**Also true:**

- `checkWorkflowContainerVolumes` calls it twice: for the services (line 830) and for the container of the job (line 838). `startJobContainer` calls that in line 289.
- One level more: `startContainer` calls `startJobContainer` (line 680), but only when the job does not run on the host itself.
- The check only runs when the options of the containers are restricted. Otherwise `checkWorkflowContainerVolumes` returns before it (line 821).
- The check refuses only paths that begin at the root. A relative path passes it. The person of request 2 did not ask for this, but it is right.
- Three lines of a test in `action_path_test.go` (319 to 321) call `checkWorkflowVolumes` directly. They may be named or left out.

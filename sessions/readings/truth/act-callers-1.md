**Must be in the answer to every request:** two functions.

1. `checkPlatform` in `cmd/actrc.go`
2. `RunContext.IsHostEnv` in `pkg/runner/run_context.go`

An answer that leaves one of them out is wrong. An answer that also names a function as a caller that does not call it is wrong. A function one level further up, or a test, may be named as long as the answer says what it is.

**Also true:**

- The calls are in line 70 (`checkPlatform`) and line 687 (`IsHostEnv`). Neither of them changes the case before the call.
- `IsHostPlatform` is in `pkg/common/host_platform.go`, line 14. It ignores the case already, with `strings.EqualFold`, and also spaces at both ends. An answer that says so helps the person of request 1, but it may be left out.
- One level more: `startContainer` and a function in `pkg/runner/action.go` (line 433) ask `IsHostEnv`. `checkPlatform` is not called by its name: it stands in a table of checks in `cmd/actrc.go`.
- `actrc_test.go`, `host_platform_test.go` and `run_context_test.go` call it too. Tests may be named or left out.

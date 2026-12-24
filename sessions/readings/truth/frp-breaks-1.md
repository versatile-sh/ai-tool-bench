**Must be in the answer to every request:** two functions, both in `pkg/metrics/text/runtime.go`.

1. `memStatsSnapshot` calls `memStatsFromRM`.
2. `runtimeFamilies` calls `memStatsSnapshot`.

It must be clear which one is the caller and which one is one step further up. An answer that leaves one of them out is wrong. An answer that also names a function as a caller that does not call it is wrong. A function one level further up, or a test, may be named as long as the answer says what it is.

**Also true:**

- The calls are in line 247 (`memStatsSnapshot`) and line 324 (`runtimeFamilies`).
- `memStatsFromRM` returns nothing today. It writes into the `runtime.MemStats` that it gets.
- One level more: nobody calls `runtimeFamilies` by its name. `Registry.RegisterRuntime` in `pkg/metrics/text/registry.go` (line 47) puts it into a list, and `Registry.gather` calls everything in that list. `NewService` in `client/service.go` calls `RegisterRuntime` (line 214).
- The test `TestMemStatsMapping` in `runtime_test.go` calls `memStatsFromRM` directly (line 61). It may be named or left out.

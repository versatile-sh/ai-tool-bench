**Must be in the answer to every request:** `newRunCommand` in `cmd/root.go`. The call of `StartHandler` stands in the function that it returns.

The way to it must be there too, in one of two forms:

- as the code is written: `Execute`, `createRootCommand`, `newRunCommand`, `StartHandler`
- as the program runs: `Execute` runs the command, cobra calls its `RunE`, and that is the function from `newRunCommand`. Then comes `StartHandler`.

Both are right for both requests. A stack trace, as in request 2, shows the second form: `createRootCommand` has returned by then, so it is not in the trace. An answer that leaves out `newRunCommand` is wrong. An answer that puts a function into the way that is not on it is wrong.

**Also true:**

- The lines in `cmd/root.go`: `Execute` calls `createRootCommand` in line 49 and runs the command in line 51. Line 61 puts `newRunCommand` into `RunE`. The call of `StartHandler` is in line 688.
- `StartHandler` is in `pkg/artifactcache/handler.go`, line 48. It is only called when the cache is not switched off and no other address for it is set.
- `main` in `main.go` calls `Execute` (line 46).

**Looks like it, but is not:** `artifacts.Serve` a few lines above starts the server for artifacts, another one with its own port.

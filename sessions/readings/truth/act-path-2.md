**Must be in the answer to every request:** the two functions between them, in this order.

1. `newRunCommand` in `cmd/root.go`
2. `StartHandler` in `pkg/artifactcache/handler.go`

The whole way is `createRootCommand`, `newRunCommand`, `artifactcache.StartHandler`, `Handler.middleware`. The first and the last one may be left out. An answer that leaves out one of the two, or puts them in the wrong order, is wrong. An answer that puts a function into the way that is not on it is wrong.

**Also true:**

- `createRootCommand` puts the function from `newRunCommand` into `RunE` (line 61), and cobra calls it later. The call of `StartHandler` is in line 688. An answer may say this or leave it out.
- `StartHandler` calls `middleware` six times, once for each address (`handler.go`, lines 98 to 103). `middleware` is in line 364.
- A request itself does not go this way. Each one goes through the function that `middleware` has returned.
- There is a flag to switch the whole cache server off, `--no-cache-server`. This is something else than the wish of the person.

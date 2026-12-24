**Must be in the answer to every request:** the two functions between them, in this order.

1. `Glob` in `hugofs/glob.go`
2. `resolveRootDirCase` in `hugofs/glob.go`

The whole way is `Client.match`, `hugofs.Glob`, `resolveRootDirCase`, `findDirEntryName`. The first and the last one may be left out. An answer that leaves out one of the two, or puts them in the wrong order, is wrong. An answer that puts a function into the way that is not on it is wrong.

**Also true:**

- The calls are in `resources/resource_factories/create/create.go`, line 331, and in `glob.go`, lines 34 and 101. `findDirEntryName` is in line 106.
- `match` does not call `Glob` at once. It hands a function with that call to `ResourceCache.GetOrCreateResources`, and the cache runs it when it has no result yet. An answer may name this as a step or leave it out.
- `resolveRootDirCase` calls `findDirEntryName` once for each folder of the path. So a deeper path means more reading, which is what the person of request 2 sees.
- `Match`, `GetMatch` and `ByType` of the same client call `match`. This is before the way that was asked for.

**Must be in the answer to every request:** two methods, both in `search/internal/snowball/runtime/env.go`.

1. `Env.SliceFrom`
2. `Env.Insert`

An answer that leaves one of them out is wrong. An answer that also names a function as a caller that does not call it is wrong. A function one level further up, or a test, may be named as long as the answer says what it is.

**Also true:**

- The calls are in line 99 and line 320. `ReplaceS` is in line 46.
- No stemmer in `search/internal/snowball/lang` calls `ReplaceS` itself. The stemmers call `SliceFrom`, `Insert` and `SliceDel`, and `SliceDel` calls `SliceFrom`. An answer may name them as the level above. As direct callers they are wrong.
- `Insert` uses the number that `ReplaceS` returns, `SliceFrom` does not.
- No test calls it.

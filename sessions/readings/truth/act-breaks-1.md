**Must be in the answer to every request:** two functions, both in `cmd/root.go`.

1. `newRunCommand` calls `newSecrets`. It is the only direct caller.
2. `createRootCommand` calls `newRunCommand`.

An answer that leaves out `newRunCommand` is wrong. An answer that also names a function as a caller that does not call it is wrong. A function one level further up, or a test, may be named as long as the answer says what it is.

**Two readings of the second level:** `newRunCommand` only builds and returns a function, and the two calls stand in that inner function. `createRootCommand` puts it into the field `RunE` of the command. Later the library cobra calls it, when `Execute` runs the command. So an answer that names `Execute` (or cobra through `RunE`) as the one above, and says so, is right too. An answer that names nobody above `newRunCommand` is wrong.

**Also true:**

- `newRunCommand` calls it twice: for the secrets (line 431) and for the variables (line 441). `createRootCommand` calls `newRunCommand` in line 61, and `Execute` calls `createRootCommand` in line 49.
- The inner function returns an `error` already, so an error of `newSecrets` can go up there. `Execute` then ends the program with code 1.
- `newSecrets` ends the program itself in `cmd/secrets.go`, line 32, when the input cannot be read. No test calls it.

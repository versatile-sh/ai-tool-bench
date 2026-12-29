**Must be in the answer:**

1. For every request: `len` of a string counts bytes. `len("café")` is 5.
2. For `cafe`, `bytes`, `loop` and `docs`: an index counts characters (runes). `"café"[3]` is `é`. So `len` and an index do not fit together, and a loop up to `len(s)` goes too far.
3. For `truncate` and `docs`: a slice counts bytes, the same unit as `len`. `title[:20]` gives the first 20 bytes.

For the request `cafe` the two values are enough: 5 and `é`.

**Also true** (`builtins.go`, `objects.go`, `vm.go`; run with the pinned version):

- `"café"[4]` is `undefined` and no error.
- An index gives a `char`, a slice gives a string.
- A slice can cut a character in two: `"café"[0:4]` is `caf` and the first of the two bytes of `é`. `"café"[0:5]` is the whole word, and `"café"[0:3]` is `caf`.
- `for c in s` goes over the characters and is safe.
- A string of ASCII letters only has the same number of both.

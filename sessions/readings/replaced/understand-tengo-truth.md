**Must be in the answer to every request, both parts:**

1. `len` of a string counts bytes: `len("café")` is 5.
2. An index and a slice count characters (runes): `"café"[3]` is `é`. So the two do not fit together, and a loop up to `len(s)` goes too far.

For the request `cafe` the two values are enough: 5 and `é`.

**Also true** (`builtins.go`, `objects.go`; run with the pinned version):

- `"café"[4]` is `undefined` and no error.
- An index gives a `char`, a slice gives a string.
- `for c in s` goes over the characters and is safe.
- A string of ASCII letters only has the same number of both.

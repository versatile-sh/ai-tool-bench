**Must be in the answer to every request:** the pattern `[9-0]`. In the raw JSON it is the string `"[9-0]"`.

**Wrong, although it looks right:** `[z-a]`, the usual example of a reversed range. `^(abc]`, `[abc` or another pattern of a different invalid case.

**Also true** (the file):

- The test is described as "a character class range in reverse order is invalid". Its `valid` value is `false`.
- It is in the group "validation of regular expressions".
- Other invalid cases are `^(abc]`, `*a`, a single backslash, `a)` and `[abc`.
- The valid cases include `([abc])+\s+$`, `a|b`, `a{2,3}`, `[^a-z]`, `a+?` and the empty string.

**Must be in the answer to every request:** 5 option sets perform an insert.

**Wrong, although it looks right:** 6 or 7. One set that might be expected to insert does `replace`. Its `args` still start with "after".

**Also true** (the fixture):

- The list has 17 option sets.
- Counting from 1, the sets that insert are numbers 6, 7, 14, 15 and 17.
- All five have `mode` and a visitor under `at` for a rule.
- Other visitors do `setName`, `setText`, `setValue`, `setFlag` or `replace`.
- The first set has `as` "bogus". No request is about it.

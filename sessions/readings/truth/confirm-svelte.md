**Must be in the answer to every request:** 7. In the else-if branch the test is `x < 7`.

**Wrong, although it looks right:** 5 or 10. 10 is the number of the first test, `x > 10`. No test in this tree uses 5.

**Also true** (the tree):

- The first block has `elseif: false` and the operator `>`.
- The second block sits in the `alternate` of the first, has `elseif: true` and the operator `<`.
- The right side is a literal with `value` 7 and `raw` "7", from position 56 to 57.
- The text of the second branch is "x is less than 7". The text of the first is "x is greater than 10".

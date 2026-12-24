**Must be in the answer, both parts:**

1. How `Round` treats a half: it goes away from zero, for plus and for minus.
   - "two-quick-ones" and "refunds": the direction for both signs has to be clear. An example for each sign is enough.
   - "prices": -2.5 becomes -3.
   - "bankers": it is not banker's rounding, and -2.5 becomes -3.
   - "switch": 2.345 becomes 2.35 and -2.345 becomes -2.35, and `RoundBank` does what the old code does.
2. `==` is wrong for comparing two decimals, and what is right: `Equal`, or `Cmp` with 0. The request "switch" also asks about the keys of a map: a decimal does not work there, and something like `String()` does.

**Also true** (`decimal.go`):

- A decimal holds a pointer to a number and an exponent. `==` compares the pointer, so two equal amounts are almost never the same.
- It also fails for amounts that were rounded to the same places. Two copies of one and the same value are the exception.
- As a key of a map a decimal has the same problem.
- `Equal` compares the values. 1.5 and 1.50 are equal there.
- `String()` drops zeros at the end, so equal amounts give the same text.
- `RoundBank(2)` gives 2.34 for 2.345, -2.34 for -2.345 and 2.36 for 2.355.
- `Cmp` returns 0 for equal amounts.

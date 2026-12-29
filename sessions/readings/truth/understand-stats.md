**Must be in the answer to every request, both parts:**

1. `Quartile` gives 1.5 for the first quarter of 1, 2, 3, 4, 5. `Percentile(data, 25)` gives 2.
2. The two use different methods. `Quartile` takes the median of the lower half, and leaves out the middle value when the number of values is odd: the median of 1 and 2 is 1.5. `Percentile` interpolates linearly between the closest ranks: rank 0.25 times (5 - 1) is 1, which is the second value.

Naming both methods is enough. An answer does not need the formula.

**Also true** (`quartile.go`, `percentile.go`; run with the pinned version):

- The upper quarter is 4.5 with `Quartile` and 4 with `Percentile(data, 75)`.
- `Percentile` is the way of `PERCENTILE.INC` in Excel, of NumPy and of R by default.
- Neither is a fault. There are several accepted definitions.
- For 10, 20 to 70 it is 20 and 60 against 25 and 55.

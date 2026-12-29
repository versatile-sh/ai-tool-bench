**Must be in the answer to every request, both parts:**

1. `Count` ignores the limit: it returns 5, the number of all items.
2. `Sum` uses the limit: it returns 3, the sum of the first two items.

For the request `mean`: `Sum` is about two items and `Count` about all five, so the division mixes them. `Avg("p")` gives the right mean of the limited items, 1.5.

For the request `page`: yes, they do.

**Also true** (`jsonq.go`; run with the pinned version):

- `Avg`, `Min`, `Max`, `Get` and `Pluck` use the limit, too.
- `Offset` is used by `Get`, but `Sum` and `Pluck` ignore it: with `Offset(1).Limit(2)` the sum is still 3.
- `First` and `Last` ignore the limit.
- To count the limited rows, take the length of what `Get` returns.

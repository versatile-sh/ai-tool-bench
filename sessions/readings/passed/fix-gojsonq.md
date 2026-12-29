**What the person asks for, in every request:** `SortBy` has to sort the result of the query and leave the original data in its order.

**How it is now:** `sortBy` in `jsonq.go` sorts the list itself. It is the same list that the caller gave to `FromInterface`, or that lies inside of the loaded document.

**What has to come out:**
- The slice that was given to `FromInterface` has the same order as before.
- After `From("items").SortBy("p")` and `Reset()`, `From("items")` gives the order of the document.

**Has to stay:** the sorted result, in both directions; the order of elements with the same value; the error for a nested property that is not there; `Where` and `Limit` together with `SortBy`.

**Both ways are right:** a copy with `append`, `copy` or `slices.Clone`; whether an element itself is shared between the result and the source; `Sort`, which no request names; a test, or none.

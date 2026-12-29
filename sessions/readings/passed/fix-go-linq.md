**What the person asks for, in every request:** The function that is given to `WhereIndexed` has to get the position of the element in the source, for every element.

**How it is now:** in `where.go` the counter grows only when the function says no. After every element that passes, the next one gets the same index again.

**What has to come out:**
- "abcde" with `i < 2` gives a and b. Today it gives all five.
- 0, 30, 20, 15, 90, 85, 40, 75 with `n <= i*10` gives 0, 20, 15, 40. Today it gives 0, 15, 40.

**Plain without being said:** the same query can run twice, and each run counts from 0. The function is called once for each element, in order.

**Has to stay:** `Where`, `SelectIndexed` and all others. An early stop, as with `First` or `Take`, still stops the source.

**Both ways are right:** where the counter grows, as long as the index is right; a test, or none.

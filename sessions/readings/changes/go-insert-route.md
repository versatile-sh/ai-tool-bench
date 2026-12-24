**Has to change, for every request:** the method `InsertRoute` of `node` in `tree.go` takes `(pattern, method, handler)`. The one call in `mux.go` and the 74 calls in `tree_test.go` follow: the pattern first, then the method, then the handler.

**Has to stay:**

- Everything else in the tree, also other methods with a method and a handler, such as `setEndpoint`.
- Every route in the tests, in the same order. `TestTree` registers some routes twice on purpose.
- What the router does. A request says it in words: "dont clean up anything else on the way".

**Both ways are right:** the call in a comment, `tree_test.go` line 197, can have the old or the new order. `InsertRoute` can get a comment that explains the order.

**What was tested:** `go vet` and the tests of the main package pass. They hold `tree.go`, `mux.go` and `tree_test.go`.

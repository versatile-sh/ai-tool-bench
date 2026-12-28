**Must be in the answer to every request:** every function outside the tests that calls `dependentImagePolicy` in `internal/images/pull.go`.

1. `imagePuller.pullDependentImages` in `internal/images/pull.go`, line 230.
2. `addDependentImagePulls` in `internal/images/pull.go`, line 514.

An answer that leaves out one of them is wrong: somebody who changes the function would miss a place. An answer that names a function as a caller that does not call it, for example one that calls another function with the same name, is wrong too.

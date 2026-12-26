**Must be in the answer to every request:** every function outside the tests that calls `Interface.MergeClause` in `clause/clause.go`.

1. `Statement.AddVar` in `statement.go`, line 195.
2. `Statement.AddClause` in `statement.go`, line 279.

An answer that leaves out one of them is wrong: somebody who changes the function would miss a place. An answer that names a function as a caller that does not call it, for example one that calls another function with the same name, is wrong too.

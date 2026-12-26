**Must be in the answer to every request:** every function outside the tests that calls `ConstraintInterface.GetName` in `schema/interfaces.go`.

1. `Migrator.DropConstraint` in `migrator/migrator.go`, line 782.
2. `Migrator.HasConstraint` in `migrator/migrator.go`, line 795.

An answer that leaves out one of them is wrong: somebody who changes the function would miss a place. An answer that names a function as a caller that does not call it, for example one that calls another function with the same name, is wrong too.

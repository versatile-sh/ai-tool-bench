**Must be in the answer to every request:** every function outside the tests that calls `Migrator.CreateConstraint` in `migrator.go`.

1. `Migrator.AutoMigrate` in `migrator/migrator.go`, line 175, 184.
2. `Migrator.MigrateColumnUnique` in `migrator/migrator.go`, line 613.

An answer that leaves out one of them is wrong: somebody who changes the function would miss a place. An answer that names a function as a caller that does not call it, for example one that calls another function with the same name, is wrong too.

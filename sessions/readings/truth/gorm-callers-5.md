**Must be in the answer to every request:** every function outside the tests that calls `callMethod` in `callbacks/callmethod.go`.

1. `BeforeCreate` in `callbacks/create.go`, line 17.
2. `AfterCreate` in `callbacks/create.go`, line 225.
3. `BeforeDelete` in `callbacks/delete.go`, line 15.
4. `AfterDelete` in `callbacks/delete.go`, line 192.
5. `AfterQuery` in `callbacks/query.go`, line 306.
6. `BeforeUpdate` in `callbacks/update.go`, line 35.
7. `AfterUpdate` in `callbacks/update.go`, line 124.

An answer that leaves out one of them is wrong: somebody who changes the function would miss a place. An answer that names a function as a caller that does not call it, for example one that calls another function with the same name, is wrong too.

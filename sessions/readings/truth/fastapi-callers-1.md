**Must be in the answer to every request:** every function outside the tests that calls `_get_computed_scope` in `fastapi/dependencies/models.py`.

1. `_get_cache_key` in `fastapi/dependencies/models.py`, line 100.
2. `get_dependant` in `fastapi/dependencies/utils.py`, line 436.

An answer that leaves out one of them is wrong: somebody who changes the function would miss a place. An answer that names a function as a caller that does not call it, for example one that calls another function with the same name, is wrong too.

**Also true:**

- Tests call it too, for example `test_derived_values_are_not_stored_on_dependant`, `test_explicit_and_generator_scopes`. Naming them is right if the answer says that they are tests.

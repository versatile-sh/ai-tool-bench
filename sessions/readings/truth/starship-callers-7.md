**Must be in the answer to every request:** every function outside the tests that calls `get_configuration_edit` in `src/configure.rs`.

1. `update_configuration` in `src/configure.rs`, line 20.
2. `toggle_configuration` in `src/configure.rs`, line 185.

An answer that leaves out one of them is wrong: somebody who changes the function would miss a place. An answer that names a function as a caller that does not call it, for example one that calls another function with the same name, is wrong too.

**Also true:**

- Tests call it too, for example `write_and_get_configuration_test`. Naming them is right if the answer says that they are tests.

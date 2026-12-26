**Must be in the answer to every request:** every function outside the tests that calls `is_arg_url` in `thefuck/rules/open.py`.

1. `match` in `thefuck/rules/open.py`, line 27.
2. `get_new_command` in `thefuck/rules/open.py`, line 35.

An answer that leaves out one of them is wrong: somebody who changes the function would miss a place. An answer that names a function as a caller that does not call it, for example one that calls another function with the same name, is wrong too.

**Also true:**

- Tests call it too, for example `test_is_arg_url`, `test_not_is_arg_url`. Naming them is right if the answer says that they are tests.

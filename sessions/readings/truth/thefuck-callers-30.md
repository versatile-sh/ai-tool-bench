**Must be in the answer to every request:** every function outside the tests that calls `_get_all_environments` in `thefuck/rules/workon_doesnt_exists.py`.

1. `match` in `thefuck/rules/workon_doesnt_exists.py`, line 20.
2. `get_new_command` in `thefuck/rules/workon_doesnt_exists.py`, line 27.

An answer that leaves out one of them is wrong: somebody who changes the function would miss a place. An answer that names a function as a caller that does not call it, for example one that calls another function with the same name, is wrong too.

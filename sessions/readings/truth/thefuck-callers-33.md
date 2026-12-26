**Must be in the answer to every request:** every function outside the tests that calls `_get_actual_file` in `thefuck/rules/grep_arguments_order.py`.

1. `match` in `thefuck/rules/grep_arguments_order.py`, line 14.
2. `get_new_command` in `thefuck/rules/grep_arguments_order.py`, line 18.

An answer that leaves out one of them is wrong: somebody who changes the function would miss a place. An answer that names a function as a caller that does not call it, for example one that calls another function with the same name, is wrong too.

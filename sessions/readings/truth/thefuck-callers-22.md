**Must be in the answer to every request:** every function outside the tests that calls `_get_matched_layout` in `thefuck/rules/switch_lang.py`.

1. `match` in `thefuck/rules/switch_lang.py`, line 107.
2. `get_new_command` in `thefuck/rules/switch_lang.py`, line 116.

An answer that leaves out one of them is wrong: somebody who changes the function would miss a place. An answer that names a function as a caller that does not call it, for example one that calls another function with the same name, is wrong too.

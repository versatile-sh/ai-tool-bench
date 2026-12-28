**Must be in the answer to every request:** `match` and `get_new_command` of `thefuck/rules/port_already_in_use.py`.

1. Both call `_get_used_port` (lines 33 and 38).

An answer that names only one of them is wrong.

**Also true:**

- Many rules have functions called `match` and `get_new_command`. Only those of this file count, so the file has to be clear.
- The rule system calls them by loading the file. Saying so is right; naming a certain caller there is not needed.
- Tests reach it too, for example `test_match`, `test_not_match`, `test_get_new_command`. Naming them is right if the answer says that they are tests.

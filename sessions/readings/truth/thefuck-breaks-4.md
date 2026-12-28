**Must be in the answer to every request:** `match` and `get_new_command` of `thefuck/rules/npm_wrong_command.py`.

1. Both call `_get_wrong_command` (lines 19 and 40).

An answer that names only one of them is wrong.

**Also true:**

- Many rules have functions with these names. Only those of this file count.
- Tests reach it too, for example `test_match`, `test_not_match`, `test_get_new_command`. Naming them is right if the answer says that they are tests.

**Looks like it, but is not:** other rules find the wrong word on their own and do not use this function.

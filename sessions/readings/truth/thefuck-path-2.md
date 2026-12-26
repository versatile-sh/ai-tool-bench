**Must be in the answer to every request:** `main`, `fix_command`, `select_command`, `read_actions`, in this order.

1. `main` in `thefuck/entrypoints/main.py` calls `fix_command` (line 31).
2. `fix_command` calls `select_command` (line 43).
3. `select_command` calls `read_actions` (`ui.py`, line 83).

An answer that skips `select_command` is wrong.

**Also true:**

- `read_actions` is only reached when confirmation is required.

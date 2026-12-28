**Must be in the answer to every request:** `main`, `create`, `get_shell_info`, `get_shell_version`, in this order.

1. `main` calls `bug_report::create` for the bug report command (`src/main.rs`, line 282).
2. `create` calls `get_shell_info` (line 15).
3. That calls `get_shell_version` (line 172).

An answer that skips `get_shell_info` is wrong.

**Also true:**

- `get_shell_version` is only reached when the shell is known.

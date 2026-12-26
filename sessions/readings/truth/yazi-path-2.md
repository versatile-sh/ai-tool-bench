**Must be in the answer to every request:** `try_absolute`, `try_absolute_impl`, `expand_home`, `user_home`, in this order.

1. `try_absolute` calls `try_absolute_impl` (`engine/local/absolute.rs`, line 11).
2. That calls `expand_home` (line 29).
3. `expand_home` calls `Uzers::user_home` (`path/expand.rs`, line 65).

An answer that names the call of `user_home` in the trash code is wrong for this way.

**Also true:**

- `user_home` is reached only for a path that starts with `~`.

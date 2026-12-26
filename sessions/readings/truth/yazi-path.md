**Must be in the answer to every request:** `refresh`, `refresh_incremental`, `prework_changed`, `affects_prework`, in this order.

1. `Checkpoint.refresh` calls `refresh_incremental` when the tabs did not change.
2. That calls `prework_changed` (line 147).
3. That calls `affects_prework` on the cause (line 99).

An answer that goes through `refresh_full` is wrong.

**Also true:**

- `prework_changed` is only asked when the user did not navigate, and `affects_prework` only when the revision changed.

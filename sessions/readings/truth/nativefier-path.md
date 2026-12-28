**Must be in the answer to every request:** `icon`, `inferIcon`, `inferIconFromStore`, `getMaxMatchScore`, in this order.

1. `icon` calls `inferIcon` (`src/options/fields/icon.ts`, line 25).
2. That calls `inferIconFromStore` (`src/infer/inferIcon.ts`, line 109).
3. That calls `getMaxMatchScore` (line 80).

An answer that puts `mapIconWithMatchScore` above `getMaxMatchScore` is wrong: both are called by `inferIconFromStore`.

**Also true:**

- `icon` only infers one when no icon was given.

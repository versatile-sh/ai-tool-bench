**Must be in the answer to every request:** `icon`, `inferIcon`, `inferIconFromStore`, `mapIconWithMatchScore`, in this order.

1. `icon` calls `inferIcon` (`src/options/fields/icon.ts`, line 25).
2. That calls `inferIconFromStore` (`src/infer/inferIcon.ts`, line 109).
3. That calls `mapIconWithMatchScore` (line 79).

An answer that skips `inferIconFromStore` is wrong.

**Also true:**

- `icon` only infers one when no icon was given.

**Must be in the answer to every request:** `asyncConfig` and `getOptions`.

1. `asyncConfig` calls `processOptions` (`src/options/asyncConfig.ts`, line 11).
2. `getOptions` calls `asyncConfig` (`src/options/optionsMain.ts`, line 255).

An answer that stops at `asyncConfig` is wrong.

**Also true:**

- Tests reach it too, for example ``. Naming them is right if the answer says that they are tests.

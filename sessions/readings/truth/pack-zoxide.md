**Must be in the answer to every request:** 8000.

**Also true** (`src/config.rs`, `maxage`, and `src/db/mod.rs`, `age`):

- It happens when the sum is more than 8000, and not yet at 8000.
- Then all ranks are made smaller by the same factor, so that the sum is 7200, which is 90 percent of the maximum.
- Folders with a rank below 1 are removed after that.
- zoxide looks at the sum after it added a folder and after an import.
- `_ZO_MAXAGE` sets another number. It has to be a whole number.
- The original has 10,000.

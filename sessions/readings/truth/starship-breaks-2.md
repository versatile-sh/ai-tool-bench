**Must be in the answer to every request:** `is_readonly_dir` and `module` of the directory module.

1. `is_readonly_dir` calls `is_write_allowed` (`src/modules/directory.rs`, line 216).
2. `module` in the same file calls `is_readonly_dir` (line 175).

An answer that stops at `is_readonly_dir` is wrong.

**Also true:**

- `is_write_allowed` has one version for Unix systems and one for Windows.
- Tests reach it too, for example `read_only_test`. Naming them is right if the answer says that they are tests.

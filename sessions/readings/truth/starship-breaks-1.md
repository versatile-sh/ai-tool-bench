**Must be in the answer to every request:** `timings`, `explain` and `main`.

1. `timings` and `explain` in `src/print.rs` call `is_empty` of a `Module`.
2. `main` calls both (`src/main.rs`, lines 292 and 293).

An answer that names callers of `is_empty` on a list or a string is wrong: these are other methods with the same name.

**Also true:**

- Tests reach it too, for example `test_module_is_empty_with_no_segments`, `test_module_is_empty_with_all_empty_segments`, `test_module_is_not_empty_with_linebreak_only`, `test_module_is_not_empty_with_space_only`. Naming them is right if the answer says that they are tests.

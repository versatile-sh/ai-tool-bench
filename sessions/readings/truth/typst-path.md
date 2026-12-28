**Must be in the answer to every request:** `compile`, `compile_once`, `write_deps`, `write_deps_json`, in this order.

1. `compile` calls `compile_once` (`crates/typst-cli/src/compile.rs`, line 48).
2. That calls `write_deps` (line 336).
3. That calls `write_deps_json` for the JSON format (`deps.rs`, line 17).

An answer that skips `write_deps` is wrong.

**Also true:**

- It only happens when a file for the dependencies was asked for.
- `watch` calls `compile_once` too. Naming it is right as an extra, not instead of `compile`.

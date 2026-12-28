**Must be in the answer to every request:** `compile`, `compile_once`, `write_deps`, `write_deps_make`, in this order.

1. `compile` calls `compile_once` (`crates/typst-cli/src/compile.rs`, line 48).
2. That calls `write_deps` (line 336).
3. That calls `write_deps_make` for the Make format (`deps.rs`, line 21).

An answer that skips `write_deps` is wrong.

**Also true:**

- `write_deps_make` needs known outputs; without them nothing is written.

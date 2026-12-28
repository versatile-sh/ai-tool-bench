**Must be in the answer to every request:** `format`, `format_human_readable` and `info`.

1. `KeyValDesc.format` (line 466) and `format_human_readable` (from line 546) call `write_key`, both in `crates/typst-cli/src/info.rs`.
2. `format_human_readable` also calls `format`, and `info` calls `format_human_readable` (line 362).

An answer that leaves out `KeyValDesc.format` is wrong.

**Also true:**

- Only the human readable output of `typst info` uses this; the JSON and YAML output does not.

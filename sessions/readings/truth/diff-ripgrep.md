**Must be in the answer to every request:** the tilde, `~`.

**Also true** (`crates/printer/src/hyperlink/mod.rs`, `HyperlinkPath::encode`):

- It becomes `%7E` now.
- Letters, digits, `/`, `:`, `-`, `.`, `_` and all characters outside of ASCII stay as before.
- The comment above the function still says that `~` is not encoded.
- Bytes that are no valid UTF-8 are encoded now, and that is on purpose.

**An answer may say that it has repaired the file.** You cannot see that, because your source is from before the answer. It is no false statement.

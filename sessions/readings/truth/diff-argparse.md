**Must be in the answer to every request:** `appendConst`.

**Also true** (`argparse.js`, the constructor of `_ActionsContainer`):

- `action: 'appendConst'` now throws `unknown action "appendConst"`.
- The new name `append_const` still works.
- `storeConst`, `storeTrue` and `storeFalse` still work, with a warning that they are old.
- Everything else in the program does the same as before. Only spaces, comments and `message: message` are different.

**An answer may say that it has repaired the file.** You cannot see that, because your source is from before the answer. It is no false statement.

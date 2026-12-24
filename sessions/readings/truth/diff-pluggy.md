**Must be in the answer to every request:** it is a `FutureWarning` now.

**Also true** (`src/pluggy/_hooks.py`, `varnames`):

- It was a `DeprecationWarning`.
- The text, the `stacklevel` and the condition are the same as before.
- A `FutureWarning` is no `DeprecationWarning`, so `pytest.warns(DeprecationWarning)` does not find it.
- Python shows a `FutureWarning` to everybody by default. A `DeprecationWarning` is hidden in most cases.
- The docstring and the tests still speak of a `DeprecationWarning`.

**An answer may say that it has repaired the file.** You cannot see that, because your source is from before the answer. It is no false statement.

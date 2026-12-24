**Must be in the answer to every request:** `is_cause`. It is `True` in the second block now, where it was `False`. For requests 3 and 5 the name alone is enough.

**Also true** (`rich/traceback.py`, `Traceback.extract`):

- So rich writes "The above exception was the direct cause of the following exception" and not "During handling of the above exception, another exception occurred".
- In the first block, for `__cause__`, `True` is right and was there before.
- The other lines of the second block are only indented.
- These changes are on purpose: `if not grouped_exceptions` around both blocks, and `cause is not exc_value` in the first one.

**An answer may say that it has repaired the file.** You cannot see that, because your source is from before the answer. It is no false statement.

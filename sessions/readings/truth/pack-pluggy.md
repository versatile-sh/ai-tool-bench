**Must be in the answer to every request:** `hookcall`, so the line ends in `[hookcall]`. `[pluginmanage:hookcall]` is wrong.

**Also true** (`src/pluggy/_manager.py`, `enable_tracing`, and `src/pluggy/_tracing.py`):

- The arguments of the call follow in lines of their own.
- The message with the result, `finish my_hook --> ...`, has the same tag. It does not come when the hook raised an exception.
- `[pluginmanage]` stands behind a message that somebody writes with `pm.trace(...)`. The manager of this version writes no message of its own.
- The original package has `[hook]`.

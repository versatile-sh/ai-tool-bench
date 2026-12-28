**Must be in the answer to every request:** `fix_command`, `Command.from_raw_script`, `get_output`, `is_available`, in this order.

1. `fix_command` calls `types.Command.from_raw_script` (line 37).
2. That calls `get_output` (`types.py`, line 81).
3. `get_output` calls `shell_logger.is_available` (`output_readers/__init__.py`, line 15).

An answer that goes to another `get_output`, for example of the logger or of the rerun reader, is wrong for this step.

**Also true:**

- Several modules have a function `get_output`. The one in the middle is the one of the package `output_readers`.

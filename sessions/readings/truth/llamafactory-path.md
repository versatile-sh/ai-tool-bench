**Must be in the answer to every request:** `launch`, `run_web_ui`, `create_ui`, `create_eval_tab`, in this order.

1. `launch` in `launcher.py` imports and calls `run_web_ui` (lines 165 to 167).
2. `run_web_ui` calls `create_ui` (`webui/interface.py`, line 97).
3. `create_ui` calls `create_eval_tab` (line 56).

An answer that goes through `create_web_demo` is wrong: the demo has no evaluation tab.

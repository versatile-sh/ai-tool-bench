**Must be in the answer to every request:** `create_ui`, `run_web_ui` and `main` of `src/webui.py`.

1. `create_ui` calls `create_footer` (`webui/interface.py`, line 65).
2. `run_web_ui` in the same file and `main` in `src/webui.py` call `create_ui`.

An answer that leaves out the second way to start the interface, `src/webui.py`, is wrong.

**Also true:**

- `launcher.py` calls `run_web_ui` further up. Naming it is right.

**Looks like it, but is not:** the demo interface for chat only has no footer.

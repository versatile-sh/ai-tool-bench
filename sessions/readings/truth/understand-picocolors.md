**Must be in the answer to every request, both parts:**

1. What turns the colors on: the variable `CI`.
2. What turns them off: the variable `NO_COLOR`, or no `CI` in the environment. One of the two is enough.

**Also true** (`picocolors.js`, the first lines):

- Only the presence of a variable counts, never its value. So `CI=false`, `CI=` and `FORCE_COLOR=0` turn the colors on, and `NO_COLOR` with any value turns them off.
- In the newest state on GitHub (read on 24 December 2026) only a variable that is not empty counts. In the source here its presence counts. An answer that names the newer rule must say that it is not the one of this version.
- `NO_COLOR` is tested first and wins over `CI` and `FORCE_COLOR`. The argument `--no-color` does the same.
- `TERM` only plays a part when the output is a terminal. For a file, `TERM=xterm-256color` turns nothing on, and `TERM=dumb` stops nothing while `CI` is set.
- Without `CI`, `FORCE_COLOR` and `--color`, a file gets plain text. Only on Windows the colors are always on.
- Variables of other tools, such as `CLICOLOR_FORCE` or `NODE_DISABLE_COLORS`, are not read.

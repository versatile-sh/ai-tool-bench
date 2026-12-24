**Must be in the answer to every request:** 22.

**Also true** (`lib/argparse.js`, the constructor of `HelpFormatter`):

- No `width` is given, so it is the 40 columns minus 2, which is 38.
- `max_help_position` becomes the smaller one of its default 24 and `width - 16`, which is 22. The second part never goes below `indent_increment * 2`, which is 4.
- From 42 columns on it is 24 again.
- The columns come from the variable `COLUMNS`, then from the terminal, then 80.
- The original package takes off 20 and not 16, and gets 18.

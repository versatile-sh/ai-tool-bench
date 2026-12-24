**Must be in the answer to every request:** two methods of `Matrix`, both in `manimlib/mobject/matrix.py`.

1. `set_column_colors`
2. `swap_entries_for_ellipses`

An answer that leaves one of them out is wrong. An answer that also names a function as a caller that does not call it is wrong. A function one level further up, or a test, may be named as long as the answer says what it is.

**Also true:**

- The calls are in line 152 and line 178. `get_columns` is in line 145.
- The person of request 1 believes that `get_columns` makes new groups each time. In this version it does not: it returns `self.columns`, which the matrix already keeps. An answer that says so is right and helps the person. An answer that only names the two methods is right too.
- Both callers change what they get: the first one sets colours, the second one replaces entries by dots.
- Code outside `manimlib`, such as the scenes of a user, can call it as well. The person asks only about `manimlib`.

**Looks like it, but is not:** `get_rows`, and `get_column` for one single column, are other methods. `swap_entries_for_ellipses` calls `get_rows` too.

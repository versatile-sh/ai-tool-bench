**Must be in the answer to every request:** two functions call `get_smooth_cubic_bezier_handle_points`, both in `manimlib/utils/bezier.py`.

1. `smooth_quadratic_path`. Its caller is `VMobject.change_anchor_mode` in `manimlib/mobject/types/vectorized_mobject.py`.
2. `get_smooth_quadratic_bezier_path_through`. Nobody in the repository calls it.

An answer that leaves one of these three functions out is wrong. An answer need not say that the second one has no caller, but a wrong caller for it is a mistake. An answer that also names a function as a caller that does not call it is wrong. A function one level further up, or a test, may be named as long as the answer says what it is.

**Also true:**

- The calls are in `bezier.py`, lines 237 and 419, and in `vectorized_mobject.py`, line 873.
- `change_anchor_mode` uses it only for the mode `true_smooth`.
- One level more: `make_smooth` and `make_jagged` call `change_anchor_mode`. Only `make_smooth(approx=False)` leads to the slow function.
- No test calls it.

**Looks like it, but is not:** `approx_smooth_quadratic_bezier_handles` in the same file works alone and does not call it.

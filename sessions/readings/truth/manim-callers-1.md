**Must be in the answer to every request:** two methods of `StringMobject`, both in `manimlib/mobject/svg/string_mobject.py`.

1. `get_submob_indices_list_by_span`
2. `get_group_part_items`

An answer that leaves one of them out is wrong. An answer that also names a function as a caller that does not call it is wrong. A function one level further up, or a test, may be named as long as the answer says what it is.

**Also true:**

- `get_submob_indices_list_by_span` calls it once (line 444), `get_group_part_items` twice (lines 486 and 498). An answer need not count them.
- `span_contains` is a static method in line 209. For two equal spans it says yes today.
- One level more: `get_specified_part_items` (line 451) and `get_submob_indices_lists_by_selector` (line 524) call the first one, and `build_groups` (line 543) calls the second one. They are no direct callers.
- No test calls it.

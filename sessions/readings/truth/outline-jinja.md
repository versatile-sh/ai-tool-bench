**Must be in the answer to every request:** the names begin with `aux_`. A number follows, such as `aux_1`. An answer that only gives `aux_` is fine.

**Also true** (`src/jinja2/compiler.py`, `temporary_identifier`):

- The number counts up from 1 in every compiled template.
- Names from the template begin with `l_`, a level and the name, such as `l_0_item`.
- Some helpers have a fixed name without a number, such as `resolve`, `undefined` and `concat`.
- `^aux_\d+$` finds the numbered ones.
- The original package has `t_`.

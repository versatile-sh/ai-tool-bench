**Must be in the answer to every request:** the default variant is `tertiary`.

**Wrong, although it looks right:** `primary`, the usual default of buttons and the first in the list. `secondary` or `danger`. `medium`, which is the default size.

**Also true** (the doc data):

- The variants are `primary`, `secondary`, `tertiary` and `danger`.
- The default of `size` is `medium`.
- `disabled`, `loading` and `fullWidth` are `false` by default.
- The default comes from `reactDocgen.props.variant.defaultValue`.
- So a button without a variant does not look like a primary one.

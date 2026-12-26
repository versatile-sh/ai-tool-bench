**Must be in the answer to every request, all five values:** `add`, `subtract`, `multiply`, `divide` and `modulo`.

**Wrong, although it looks right:** a list with `power` or `exponent`. A list without `modulo`. `sqrt` as a value of `operation`.

**Also true** (the spec):

- The path is `/calculator/{operation}/{a}/{b}`, a GET request. `a` and `b` are numbers.
- `operation` is a string limited to those five values.
- Square root has its own path, `/calculator/sqrt/{a}`.
- The description of the plugin also names modulo and square root.

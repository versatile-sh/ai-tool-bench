**Must be in the answer to every request:** 32, as the first index that gives an object. "Up to 31 it is an array" says the same.

**Also true** (`lib/parse.js`):

- The code makes an array when the index is lower than `arrayLimit`, and the default of that is 32. So `a[31]=x` gives `{ a: ['x'] }` and `a[32]=x` gives `{ a: { 32: 'x' } }`.
- One entry with an index of 32 or more turns the whole list into an object.
- `qs.parse(text, { arrayLimit: 100 })` changes it. With `throwOnLimitExceeded: true` there is an error and no object.
- The original package has 20.

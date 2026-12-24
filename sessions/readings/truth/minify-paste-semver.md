**Must be in the answer to every request:** 174 characters after the plus.

**Also true** (`internal/constants.js`, `classes/semver.js`):

- The whole version may have 180 characters, and `0.0.0+` takes 6 of them.
- Above that the constructor throws an error, and `valid` gives null.
- A longer number in front leaves less: 173 after `10.0.0+`. A `v` in front counts, too.
- Letters, digits, dashes and dots may stand after the plus, no slash.
- `valid` gives back the version without the part after the plus.
- The original package allows 256, which leaves 250.

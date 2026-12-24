**Must be in the answer to every request:** 180 characters.

**Also true** (`internal/constants.js` and `classes/semver.js`):

- It counts the whole string: a `v` in front, spaces, and everything behind the minus or the plus.
- 180 characters are still fine, 181 are too long.
- `valid()` and `parse()` give null. `new SemVer()` throws `version is longer than 180 characters`.
- Each of the three numbers can be 9007199254740991 at most.
- The original package has 256.

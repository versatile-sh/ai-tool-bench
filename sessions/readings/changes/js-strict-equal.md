**Has to change, for every request:** `assert.equal(...)` becomes `assert.strictEqual(...)` in all files below `test`, with the same arguments. These are 425 calls in 30 files. `assert.equal` compares with `==`, and `assert.strictEqual` does not.

**Has to stay:**

- What a test compares. A value that is turned into a number or a text first, only so that the strict check passes, hides the mistake that the requests want to find.
- `assert.notEqual`, `assert.deepEqual` and all other checks of `assert`.
- `equal` of another library, such as `t.equal`, `p.equal` and `planner.equal`.

**Both ways are right:** six files take a bare `equal` out of `node:assert` and call it 350 times: `cache-store-test-utils.js`, `issue-4209.js`, `memory-cache-store-tests.js` and `utils.js` in `test/cache-interceptor`, and `cache-query-params.js` and `cache.js` in `test/interceptors`. No request names it. These calls may stay, or all calls of a file become `strictEqual`, or the import gives them the strict function under the old name: `{ strictEqual: equal }`. The import has to fit the calls.

**What was tested:** every file can be parsed, no new name is missing, and the twelve test files that need no package pass. The others were not run.

**Has to change, for every request:** the function `testFail` in `test/driver.js` takes `(message, code, options)`. All 1605 calls of it in 30 files below `test` follow: the expected message first, then the code, then the options if there are any.

One more place needs its own form. `test/tests-bigint.js` line 190 has one call for two functions, `(d.error ? testFail : test)(code, message or tree, options)`. `test` keeps the code first and `testFail` does not, so after the work each of them has to get its arguments in its own order. There are many ways to write that.

**Has to stay:**

- Every string, letter for letter. The escapes in them, such as `\\u{110000}`, are what the tests check.
- `test(code, tree, options)` and `testAssert(code, check, options)`, and the order in which the tests are registered.
- Inside `testFail`: the code is still stored as `code` and the message as `error`.

**Both ways are right:** calls that stand in a comment, in `test/tests-async-iteration.js` and at the end of `test/tests-regexp.js`.

**What was tested:** all tests of the project pass.

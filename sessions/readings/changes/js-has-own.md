**Has to change, for every request:** `Object.prototype.hasOwnProperty.call(a, b)` becomes `Object.hasOwn(a, b)`, with the arguments in the same order. These are six places: one in `src/impl/util.js`, one in `test/datetime/regexParse.test.js`, and two each in `test/datetime/tokenParse.test.js` and `test/interval/many.test.js`.

**Has to stay:**

- The function `hasOwnProperty(obj, prop)` in `src/impl/util.js` keeps its name and is still exported. `src/duration.js` and `src/impl/tokenParser.js` import it and call it with an object and a name.
- What each test compares.
- In `package.json`, the version of the package and the versions of Node that it is made for. Nobody asks for another one.

**Both ways are right:** `hasOwnProperty` can be a function with `return Object.hasOwn(obj, prop)` in it, or a constant with `Object.hasOwn` as its value. It takes the same two arguments and gives the same answer.

**What was tested:** every file can be parsed, and a small program of ours gets the same dates and durations from `src` as before. The tests of the project were **not** run, so look closely at a change in `test`.

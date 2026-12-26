**Must be in the answer to every request:** every function outside the tests that calls `normalizePlatform` in `src/options/optionsMain.ts`.

1. `userAgent` in `src/options/fields/userAgent.ts`, line 55.
2. `getOptions` in `src/options/optionsMain.ts`, line 211.

An answer that leaves out one of them is wrong: somebody who changes the function would miss a place. An answer that names a function as a caller that does not call it, for example one that calls another function with the same name, is wrong too.

**Also true:**

- Tests call it too, for example ``. Naming them is right if the answer says that they are tests.

**Must be in the answer to every request:** every function outside the tests that calls `isWindows` in `src/helpers/helpers.ts`.

1. `trimUnprocessableOptions` in `src/build/buildNativefierApp.ts`, line 106.
2. `buildNativefierApp` in `src/build/buildNativefierApp.ts`, line 179.
3. `getAllowedIconFormats` in `src/helpers/helpers.ts`, line 107.
4. `iconShellHelper` in `src/helpers/iconShellHelpers.ts`, line 27.
5. `parseJson` in `src/utils/parseUtils.ts`, line 50.

An answer that leaves out one of them is wrong: somebody who changes the function would miss a place. An answer that names a function as a caller that does not call it, for example one that calls another function with the same name, is wrong too.

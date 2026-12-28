**Must be in the answer to every request:** every function outside the tests that calls `dirExists` in `src/helpers/fsHelpers.ts`.

1. `findUpgradeAppResourcesDir` in `src/helpers/upgrade/upgrade.ts`, line 22.
2. `getInjectPaths` in `src/helpers/upgrade/upgrade.ts`, line 149.
3. `findUpgradeApp` in `src/helpers/upgrade/upgrade.ts`, line 173.
4. `useOldAppOptions` in `src/helpers/upgrade/upgrade.ts`, line 222.

An answer that leaves out one of them is wrong: somebody who changes the function would miss a place. An answer that names a function as a caller that does not call it, for example one that calls another function with the same name, is wrong too.

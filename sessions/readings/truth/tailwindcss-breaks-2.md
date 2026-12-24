**Must be in the answer to every request:** two functions call `resolveJsId`, both in `packages/@tailwindcss-upgrade/src/utils/package-version.ts`.

1. `getPackageVersion`. Nobody calls it.
2. `getPackageVersionSync`. One place calls it: the function that `utils/version.ts` gives to `new DefaultMap(...)` for its variable `cache`, at the top level of the file.

For the second level it is right to name `cache`, the top level of `version.ts`, or `installedTailwindVersion`, which is the function that reads `cache`. An answer that leaves out one of the two functions, or `version.ts`, is wrong. An answer need not say that `getPackageVersion` has no caller. An answer that also names a function as a caller that does not call it is wrong. A function one level further up, or a test, may be named as long as the answer says what it is.

**Two readings of the top level, for request 2:** loading `version.ts` only makes the map. The function in it runs later, when `installedTailwindVersion` asks `cache`. So "it stands at the top level" is right, and "it does not run while the file is loaded" is right too.

**Also true:**

- The calls are in `package-version.ts`, lines 11 and 22, and in `version.ts`, line 25. `resolveJsId` is in `utils/resolve.ts`, line 30.
- Further up are `isMajor`, `isGreaterThan`, `expectedTailwindVersion` and `run` in `index.ts`. They may be named as further levels.
- `getPackageVersion` is async already. `getPackageVersionSync` and all above it are not, so they would have to change.

**Looks like it, but is not:** `packages/@tailwindcss-node/src/compile.ts` has its own `resolveJsId`, called by `loadModule`. It belongs to another package.

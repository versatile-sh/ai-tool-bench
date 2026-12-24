**Must be in the answer to every request:** two functions, both in `packages/@tailwindcss-upgrade/src`.

1. `migratePostCSSConfig` in `codemods/config/migrate-postcss.ts`
2. `run` in `index.ts`

An answer that leaves one of them out is wrong. An answer that also names a function as a caller that does not call it is wrong. A function one level further up, or a test, may be named as long as the answer says what it is.

**Also true:**

- `migratePostCSSConfig` calls it three times (lines 107, 115 and 122), `run` twice (lines 71 and 274). An answer need not count them.
- `pkg` is in `utils/packages.ts`, line 25. For the new name the two imports have to change too: line 3 of `migrate-postcss.ts` and line 23 of `index.ts`.
- No test calls it.

**Looks like it, but is not:** the parameter `pkg` of `getPackageVersion` and `getPackageVersionSync` in `utils/package-version.ts`, and the loop variable `pkg` in `integrations/utils.ts`.

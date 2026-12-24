**Must be in the answer to every request:** the two functions between them, in this order.

1. `analyze` in `codemods/css/analyze.ts`. In `index.ts` it is imported under the name `analyzeStylesheets`, so both names are right.
2. `Stylesheet.analyzeImportPaths` in `stylesheet.ts`

The whole way is `run`, `analyze`, `analyzeImportPaths`, `pathsToRoot`. The first and the last one may be left out. An answer that leaves out one of the two, or puts them in the wrong order, is wrong. An answer that puts a function into the way that is not on it is wrong.

**Also true:**

- All files are in `packages/@tailwindcss-upgrade/src`. The calls are in `index.ts`, line 130, `analyze.ts`, line 170, and `stylesheet.ts`, line 226.
- `analyze` calls `analyzeImportPaths` once for each stylesheet with a file, and `pathsToRoot` goes through every way over the imports up to a root. So the work grows with the number of ways. The person of request 1 suspects this, but did not ask for the reason.

**Looks like it, but is not:** `run` also calls `Stylesheet.load`, `migrateStylesheet` and `splitStylesheets`. They do not lead to `pathsToRoot`.

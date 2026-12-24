**Must be in the answer to every request:** the two functions between them, in this order.

1. `migrate` in `codemods/css/migrate.ts`. In `index.ts` it is imported under the name `migrateStylesheet`, so both names are right.
2. `migrateContents` in the same file

The whole way is `run`, `migrate`, `migrateContents`, `Stylesheet.fromString`. The first and the last one may be left out. An answer that leaves out one of the two, or puts them in the wrong order, is wrong. An answer that puts a function into the way that is not on it is wrong.

**Two readings:** this is the way in the code, but a real upgrade never goes the last step. `migrateContents` calls `fromString` only when it gets a text, and `run` and `migrate` give it a `Stylesheet`. Only tests give it a text. An answer that names both functions and adds this is right, and it helps the person of request 1 more: in an upgrade the files are read and parsed by `Stylesheet.load`, which `run` calls in line 114.

**Also true:**

- All files are in `packages/@tailwindcss-upgrade/src`. The calls are in `index.ts`, line 211, and in `migrate.ts`, lines 32 and 41. `fromString` is in `stylesheet.ts`, line 87.
- `run` already catches errors of `migrateStylesheet` for each file.

**Looks like it, but is not:** `codemods/template/migrate.ts` has functions with the same two names, `migrate` and `migrateContents`. They change templates, and they do not call `fromString`.

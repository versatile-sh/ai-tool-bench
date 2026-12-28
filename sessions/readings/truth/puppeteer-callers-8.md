**Must be in the answer to every request:** every function outside the tests that calls `folder` in `packages/browsers/src/browser-data/chromedriver.ts`.

1. `resolveDownloadPath` in `packages/browsers/src/browser-data/chromedriver.ts`, line 45, 46.
2. `relativeExecutablePath` in `packages/browsers/src/browser-data/chromedriver.ts`, line 58, 64, 70.

An answer that leaves out one of them is wrong: somebody who changes the function would miss a place. An answer that names a function as a caller that does not call it, for example one that calls another function with the same name, is wrong too.

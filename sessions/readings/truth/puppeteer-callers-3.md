**Must be in the answer to every request:** every function outside the tests that calls `archive` in `packages/browsers/src/browser-data/chromium.ts`.

1. `resolveDownloadPath` in `packages/browsers/src/browser-data/chromium.ts`, line 56.
2. `relativeExecutablePath` in `packages/browsers/src/browser-data/chromium.ts`, line 78.

An answer that leaves out one of them is wrong: somebody who changes the function would miss a place. An answer that names a function as a caller that does not call it, for example one that calls another function with the same name, is wrong too.

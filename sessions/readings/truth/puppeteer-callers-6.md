**Must be in the answer to every request:** every function outside the tests that calls `Deferred.resolved` in `packages/puppeteer-core/src/util/Deferred.ts`.

1. `CdpTarget.load` in `packages/puppeteer-core/src/cdp/Target.ts`, line 162.
2. `CdpTarget.isClosed` in `packages/puppeteer-core/src/cdp/Target.ts`, line 210, 211.
3. `CdpTarget.close` in `packages/puppeteer-core/src/cdp/Target.ts`, line 407.
4. `CdpTarget._checkIfInitialized` in `packages/puppeteer-core/src/cdp/Target.ts`, line 478.
5. `PageTarget._checkIfInitialized` in `packages/puppeteer-core/src/cdp/Target.ts`, line 567.

An answer that leaves out one of them is wrong: somebody who changes the function would miss a place. An answer that names a function as a caller that does not call it, for example one that calls another function with the same name, is wrong too.

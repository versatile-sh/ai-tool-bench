**Must be in the answer to every request:** every function outside the tests that calls `Touchscreen.removeHandle` in `packages/puppeteer-core/src/api/Input.ts`.

1. `BidiTouchHandle.end` in `packages/puppeteer-core/src/bidi/Input.ts`, line 793.
2. `CdpTouchHandle.end` in `packages/puppeteer-core/src/cdp/Input.ts`, line 566.

An answer that leaves out one of them is wrong: somebody who changes the function would miss a place. An answer that names a function as a caller that does not call it, for example one that calls another function with the same name, is wrong too.

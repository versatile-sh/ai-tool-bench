**Must be in the answer to every request:** `createUserContext`, `create` of `BidiBrowser`, and what calls these two.

1. `create` of `BidiBrowser` (`bidi/Browser.ts`, line 165) and `createUserContext` of the core `Browser` (`bidi/core/Browser.ts`, line 233) call `setDownloadBehavior`.
2. `createBrowserContext` calls `createUserContext`. `_connectToBiDiBrowser`, `createBiDiOverCdpBrowser` and `createBiDiBrowser` call `BidiBrowser.create`.

An answer that leaves out the way through a new browser context is wrong. An answer that names the callers of the CDP method with the same name is wrong.

**Also true:**

- It is only called when a download behavior was given.

**Looks like it, but is not:** `setDownloadBehavior` of a browser context in `cdp/Browser.ts` is another method.

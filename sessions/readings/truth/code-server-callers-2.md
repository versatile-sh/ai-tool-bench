**Must be in the answer to every request:** two functions.

1. `authenticateOrigin` in `src/node/http.ts`
2. `maybeProxy` in `src/node/routes/domainProxy.ts`

An answer that leaves one of them out is wrong. An answer that also names a function as a caller that does not call it is wrong. A function one level further up, or a test, may be named as long as the answer says what it is.

Request 1 asks where it is called. So for that request the place of each call is enough: the file with the line, or with the code of the call. The name of the function may be missing there.

**Also true:**

- The calls are in `http.ts`, line 418, and `domainProxy.ts`, line 38. `getHost` is in line 509.
- `authenticateOrigin` asks for the port from the proxy too (`true` as the second argument), `maybeProxy` does not.
- `getHost` reads `Forwarded` first, then `X-Forwarded-Host`, then `Host`. When a header has several values, the first one counts. This can help the person of request 2, but the question is only who calls it.
- One level more: `ensureOrigin` calls `authenticateOrigin`, and the two handlers in `domainProxy.ts` call `maybeProxy`. Request 2 wants only the direct ones, so in that answer they must not stand as callers.
- One test calls it, in `test/unit/node/http.test.ts`.

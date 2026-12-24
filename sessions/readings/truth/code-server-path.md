**Must be in the answer to every request:** the two functions between them, in this order.

1. `ensureOrigin` in `src/node/http.ts`
2. `authenticateOrigin` in `src/node/http.ts`

The whole way is `wsProxy`, `ensureOrigin`, `authenticateOrigin`, `getHost`. The first and the last one may be left out. An answer that leaves out one of the two, or puts them in the wrong order, is wrong. An answer that puts a function into the way that is not on it is wrong.

**Also true:**

- The calls are in `src/node/routes/pathProxy.ts`, line 77, and in `http.ts`, lines 365 and 418. `getHost` is in line 509.
- `authenticateOrigin` calls `getHost` only when the request has an origin that is not on the list of trusted ones. Then it compares the two.
- `ensureOrigin` turns every error of this check into "Forbidden". This is what the person of request 2 sees. The person asked for the way, not for the reason.

**Looks like it, but is not:** `maybeProxy` in `domainProxy.ts` calls `getHost` too, for every websocket and before `wsProxy` starts. It is another way and not between these two.

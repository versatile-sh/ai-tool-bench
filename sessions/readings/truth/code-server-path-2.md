**Must be in the answer to every request:** the two functions between them, in this order.

1. `ensureOrigin` in `src/node/http.ts`
2. `authenticateOrigin` in `src/node/http.ts`

The whole way is `wsProxy`, `ensureOrigin`, `authenticateOrigin`, `isTrustedOrigin`. The first and the last one may be left out. An answer that leaves out one of the two, or puts them in the wrong order, is wrong. An answer that puts a function into the way that is not on it is wrong.

**Also true:**

- The calls are in `src/node/routes/pathProxy.ts`, line 77, and in `http.ts`, lines 365 and 414. `isTrustedOrigin` is in line 380.
- For request 2: `isTrustedOrigin` compares the host of the page with its port, and without `https://`. An entry must have the same form, or be `*`, or begin with `*.`. An answer need not say this.
- After `ensureOrigin`, `wsProxy` calls `ensureAuthenticated`. This can refuse the websocket too, but with another error.

**Looks like it, but is not:** `getHost` and `hostMatchesOrigin` come after `isTrustedOrigin`, when the origin is not trusted. They are not between.

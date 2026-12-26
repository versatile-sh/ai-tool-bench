**Must be in the answer to every request:** `auth` and the `handle` functions of the API routes.

1. `auth` in `app/api/auth.ts` is the only function that calls `getIP` (line 39).
2. 16 functions called `handle`, one per provider file under `app/api/`, call `auth`.

An answer that names only `auth` is wrong: every provider route depends on it. Naming the provider files is as good as naming each `handle`.

**Also true:**

- The value is only written to the log.

**Looks like it, but is not:** `getIP` is private to `auth.ts`. Other files that read the address of a request have their own code.

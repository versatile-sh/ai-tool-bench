**Must be in the answer to every request:** the four functions `main`, `Run`, `install`, `installNSS`, in this order.

1. `main` calls the method `Run` in `main.go`.
2. `Run` calls `install` when the install flag is set (line 180).
3. `install` calls `installNSS` (line 282).

An answer that puts `installNSS` directly under `Run`, or adds a function that is not on the way, is wrong.

**Also true:**

- `install` only calls it when the store "nss" is enabled, the certificate is not there yet and `certutil` exists.

**Looks like it, but is not:** `installJava` and `installPlatform` install into other stores.

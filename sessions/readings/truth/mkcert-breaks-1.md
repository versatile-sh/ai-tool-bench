**Must be in the answer to every request:** six methods of `mkcert`, in `truststore_nss.go` and `main.go`.

1. `checkNSS`, `installNSS` and `uninstallNSS` in `truststore_nss.go` call `forEachNSSProfile` directly. They pass it a function for each profile.
2. `Run` and `install` in `main.go` call `checkNSS`; `install` also calls `installNSS`; `uninstall` calls `uninstallNSS`.

An answer that leaves out one of the three direct callers is wrong. Somebody who changes the count it returns would then miss a place that compares it with 0.

**Also true:**

- `checkNSS` and `installNSS` use the returned count; `uninstallNSS` ignores it.
- `installNSS` calls `checkNSS` too.

**Looks like it, but is not:** the Java and system trust stores have their own functions and do not walk these profiles.

**Must be in the answer to every request:** the four functions `main`, `Run`, `uninstall`, `uninstallNSS`, in this order.

1. `main` calls `Run`.
2. `Run` calls `uninstall` when the uninstall flag is set (line 185).
3. `uninstall` calls `uninstallNSS` (line 310).

An answer that goes through `install` is wrong: that way adds the certificate and does not remove it.

**Also true:**

- It only happens when the store "nss" is enabled and `certutil` exists.

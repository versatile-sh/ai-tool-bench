**Must be in the answer to every request:** `processTCP`, `transport` and `Process` of the SOCKS `Server`, in `proxy/socks/server.go`.

1. `processTCP` (line 83) and `transport` (lines 149 and 151) call `policy`.
2. `Process` calls `processTCP` (line 74).

An answer that leaves out `transport` is wrong.

**Also true:**

- `processTCP` calls `transport` as well (line 131).

**Looks like it, but is not:** other proxies have their own `policy` method. A change here does not touch them.

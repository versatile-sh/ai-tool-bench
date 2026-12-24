**Must be in the answer to every request:** 35.

**Also true** (`httpx/_config.py`, `DEFAULT_LIMITS`):

- It is the number for the whole pool of the client, and not for each host.
- All connections together, busy or idle, can be 100.
- An idle connection is only used again for 5 seconds. After that it is closed.
- `httpx.Limits(max_keepalive_connections=...)` sets another number.
- `Client` and `AsyncClient` have the same defaults.
- The original package has 20.

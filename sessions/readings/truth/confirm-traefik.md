**Must be in the answer to every request:** `dashboard@internal` has the lower priority.

**Wrong, although it looks right:** `api@internal`. The two numbers differ only in the last digit, and the API one is the higher.

**Also true** (the routers):

- `dashboard@internal` has 9223372036854775805 and `api@internal` has 9223372036854775806.
- In Traefik the higher number wins, so the API router is tried before the dashboard router.
- `api@internal` matches `PathPrefix(`/api`)` and `dashboard@internal` matches `PathPrefix(`/`)`.
- Both use the entry point `traefik`.
- The two zookeeper routers have priority 42 and use the entry point `web`.
- JSON readers that use floating point numbers can show both large values as equal.

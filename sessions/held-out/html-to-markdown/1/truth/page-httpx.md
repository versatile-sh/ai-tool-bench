**Must be in the answer to every request:** 8 seconds.

**Also true** (the page about timeouts):

- They count from the last sign of life on the network. A long answer is fine as long as something comes at least every 8 seconds.
- Connect, read, write and pool have 8 seconds each.
- `httpx.get(url, timeout=30.0)` or `httpx.Client(timeout=30.0)` changes it. `timeout=None` switches it off.
- The errors are kinds of `TimeoutException`, such as `ReadTimeout`.
- requests has no timeout by default.
- The original page has 5 seconds.

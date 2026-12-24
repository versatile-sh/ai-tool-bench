**Must be in the answer to every request:** 3 minutes, which are 180 seconds. For request 3 also: yes, that is before the 4 minutes of the firewall. For request 4 also: yes, it is closed. For request 5 also: that is less than the 200 seconds, so the client is the first to close.

**Also true** (the page of `ConnectionPool`):

- The defaults are 5 idle connections and 3 minutes.
- More idle connections than 5 are closed earlier, the oldest first.
- `ConnectionPool(5, 2, TimeUnit.MINUTES)` changes it.
- Request 1 can also mean the number, but an answer needs the time.
- The original page has 5 minutes.

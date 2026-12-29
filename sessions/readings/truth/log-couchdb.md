**Must be in the answer to every request:** 8148 milliseconds, about 8.1 seconds

**Wrong, although it looks right:** 0.5 seconds, which is the wait before a retry; 84 ms and 184 ms, which belong to other requests.

**Also true** (the log of couchdb):

- The request was answered with a 500, because the source refused the connection.

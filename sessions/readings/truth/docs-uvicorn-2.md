**Must be in the answer to every request:** the option `--limit-connection-max-age`. Its forms `limit_connection_max_age` in code and `UVICORN_LIMIT_CONNECTION_MAX_AGE` as a variable are right, too.

Request 4 also wants five minutes, which is the value 300. The value is in seconds.

**Wrong, although it looks right:**

- `--limit-max-requests`. It ends the whole process.
- `--timeout-keep-alive`. It closes only connections that are idle.
- "uvicorn has no option for this", or a proxy in front as the only answer.

**Also true** (the page about the behaviour of the server):

- Without the option there is no limit.
- An older connection closes after the next request that it serves, and the client opens a new one. Over HTTP/1.1 the response says `Connection: close`, and over HTTP/2 uvicorn sends GOAWAY.
- An idle connection is not closed because of its age.
- The limit of each connection is up to 10% shorter, at random, so that not all of them come back together.
- Behind a proxy that spreads every single request the option is not needed. A Kubernetes Service spreads only new connections.

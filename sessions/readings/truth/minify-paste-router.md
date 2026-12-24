**Must be in the answer to every request:** 150. For request 4 also: yes, it is counted for each request.

**Also true** (`index.js`, `handle`, and `lib/route.js`, `dispatch`):

- `sync` is a variable inside of the function that handles one request. So every request starts at 0, and requests at the same time do not share it. A nested router and a route have a counter of their own, with the same limit.
- 150 handlers run directly, one inside of the other. The call for the 151st goes through `setImmediate`. The router makes the first of these calls itself.
- After that it counts from the start again, so a list of 400 waits twice.
- A handler that calls `next` later, after something asynchronous, starts the count again as well.
- Only layers that fit to the request count, not those that are skipped.
- The original package has 100.

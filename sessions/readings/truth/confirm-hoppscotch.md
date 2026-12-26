**Must be in the answer to every request:** the parameter `inactive-key`, with the value `inactive-param`.

Request 2 asks which parameter it is and what value it carries, like the others.

**Wrong, although it looks right:** `Inactive-Header` with the value "Inactive Header". That is a switched off header, not a query parameter.

**Also true** (the collection):

- The active parameter is `key` with the value `value`.
- The request `req-v1` is a GET to `https://echo.hoppscotch.io`.
- A folder `coll-v1-child` holds a request `req-v1-II` with the same parameters and headers.
- The test script expects `inactive-key` to be absent from the response.
- The header `Authorization` is active, with `Bearer token123`.

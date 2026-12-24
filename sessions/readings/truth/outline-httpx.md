**Must be in the answer to every request:** PATCH, and no other method for a 301.

**Also true** (`httpx/_client.py`, `_redirect_method`):

- After a 301 every other method stays as it is, POST too.
- After a 302 or a 303 every method except HEAD becomes a GET.
- After a 307 or a 308 the method stays.
- When the method becomes GET, the body of the request is dropped.
- The original package does it for POST, and not for PATCH.

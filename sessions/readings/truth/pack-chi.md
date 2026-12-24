**Must be in the answer to every request:** 9 digits. The id of the first request ends in `-000000001`.

**Also true** (`middleware/request_id.go`, `RequestID`):

- The number is filled up with zeros in front. After 999,999,999 requests it gets longer, and nothing is cut off.
- After a restart the counter begins at 1 again.
- When a request has a header `X-Request-Id`, this value is the id, and there is no counter.
- The id is the host name, a slash, ten random characters, a dash and the counter.
- The original package has 6 digits.

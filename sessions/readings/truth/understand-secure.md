**Must be in the answer to every request, both parts:**

1. One matching header is enough. The entries are joined with "or". The other header may be missing or may say `http`.
2. The value is compared exactly. `HTTPS` in capitals does not count, and neither does `https,http`. Such a request is redirected.

**Also true** (`secure.go`, `isSSL`; run with the pinned version):

- The name of a header may be written in capitals or not: `x-forwarded-proto` is the same.
- When `r.TLS` is set, the headers are not read at all.
- `r.Header.Get` gives only the first value when a header is there more than once.
- A map cannot hold two values for one header name, so `https` and `HTTPS` cannot both be allowed for the same header. The proxy has to send `https`.

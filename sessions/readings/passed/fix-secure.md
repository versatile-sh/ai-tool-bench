**What the person asks for, in every request:** A redirect to https must not change the URL of the request that came in.

**How it is now:** `processRequest` in `secure.go` takes `url := r.URL`, which is a pointer, and writes the scheme and the host through it. So whoever looks at the request afterwards sees the new address.

**What has to come out:** `r.URL` is the same before and after, with scheme, host, path and query. `Location` in the answer is the same as today.

**Plain without being said:** the same for the second redirect in this function, the one of `SSLForceHost`. Requests `logger` and `steps` say so.

**Has to stay:** the address and the status of every redirect, and requests that are not redirected.

**Both ways are right:** a copy of the URL with `*r.URL`, or a new one put together from its parts, as long as no part gets lost; a test, or none.

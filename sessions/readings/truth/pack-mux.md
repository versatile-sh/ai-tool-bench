**Must be in the answer to every request:** 302, which is `http.StatusFound`.

**Also true** (`regexp.go`, `setMatch`):

- It works in both directions: the slash is added or taken away, so that the path is the one of the route.
- The redirect for double slashes is another one. It comes from `ServeHTTP` in `mux.go` and has the status 301.
- After a 302 a client may send a GET, also when the first request was a POST (RFC 9110, section 15.4.3).
- A route with `PathPrefix` ignores the setting.
- The original package has 301.

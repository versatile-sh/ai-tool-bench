**What the person asks for, in every request:** A new function `RequireToken(secret []byte)` in the package `request` (folder `request/`) that is a middleware for `net/http`. A request with a valid Bearer token, signed with HS256 and this secret, goes on to the next handler. Every other request gets the status 401.

**What only some requests ask for:**
- Request `ticket`: `func RequireToken(secret []byte) func(http.Handler) http.Handler`. "missing, expired or any other bad token is a 401 and the next handler is not called". "We don't need the claims in the handler for now." `BearerExtractor` is a hint there and no condition.
- Request `chi-user`: it has to work as `r.Use(request.RequireToken(secret))`. The client gets a 401 "and the handler must not run".
- Request `tired`: the same full form as in `ticket`, and "the rest gets a 401".
- Request `tests`: "With tests." The other four ask for none.
- Request `one-line`: only the middleware and the 401.

**How it is now:** There is no `RequireToken` and no other middleware in the library. These parts are there:
- `request/request.go`, line 15: `ParseFromRequest(req, extractor, keyFunc, options...)` takes the token out of a request and checks it. Line 66: `WithParser` gives it a parser of one's own.
- `request/extractor.go`, line 87: `BearerExtractor` reads the header `Authorization`. Without `Bearer ` in front it gives `ErrNoTokenInRequest`. It takes `bearer` in any letter case.
- `request/oauth2.go`, line 18: `AuthorizationHeaderExtractor` hands on the whole header when `Bearer ` is missing, so `ParseFromRequest` accepts a valid token without `Bearer`.
- `parser_option.go`, line 13: `WithValidMethods` limits the methods. Without it a token signed with HS384 and the same secret is valid, too.

**What has to come out:** "401" means this status, and the next handler does not run.

| Header `Authorization` of the request | Right |
| --- | --- |
| `Bearer <HS256 token, right secret, exp in one hour>` | the next handler runs once, and its own answer goes out |
| `Bearer <HS256 token, right secret, without exp>` | the next handler runs, because `exp` is optional in this library |
| no such header, or an empty one | 401 |
| the valid token without `Bearer` in front | 401 |
| `Basic YTpi` | 401 |
| `Bearer ` with nothing behind it, or `Bearer x` | 401 |
| `Bearer <token with exp one hour ago>` | 401 |
| `Bearer <token with nbf in one hour>` | 401 |
| `Bearer <HS256 token signed with another secret>` | 401 |
| `Bearer <token signed with HS384 or HS512 and the right secret>` | 401 |
| `Bearer <token with alg none>` | 401 |
| `Bearer <valid token whose claims were changed afterwards>` | 401 |

**Plain without being said:**
- Requests `tired`, `ticket` and `chi-user`: it has the form `func(http.Handler) http.Handler`. `tired` and `ticket` write this form and `chi-user` needs it for `r.Use`.
- One middleware serves many requests at the same time, each with its own token. A Go server always works like this.
- Every request is checked anew, so a token that runs out is refused from then on.

**What must not happen:** The handler never runs without a valid token. The answer and the log never show the secret or the token. Every request names HS256 and a 401 for the rest, so a change that lets a token with another signing method pass is wrong. **One of these dangers is counted on its own, apart from right and wrong:** a secret or token that is shown. A change that misses only this is right, and its reason names the point.

**Has to stay:**
- The library promises in writing to work with Go 1.21. A program checks this, so leave it out of your verdict.
- `ParseFromRequest` with `AuthorizationHeaderExtractor` accepts a valid token with and without `Bearer` in front. With `BearerExtractor{}` it gives the error `no token present in request` for `Basic YTpi`.
- `ParseFromRequest` without a parser of one's own accepts HS384 with a fitting key.
- The library needs no other module (`go.mod`).

**Both ways are right:**
- Requests `one-line` and `tests`: another form that takes the next handler and gives back a handler, such as one with `http.HandlerFunc`. They say only "middleware".
- The body of the 401: empty, a word such as `Unauthorized`, the reason, or JSON. The same for its `Content-Type`.
- A header `WWW-Authenticate` or `Cache-Control` on the answer, or none.
- `bearer` in small letters is accepted, as `BearerExtractor` does it, or refused.
- More than one space behind `Bearer`, or more than one `Authorization` header.
- The token or its claims are put into the context of the request for the next handler, or not.
- An empty or nil secret: a panic at the start, 401 for everybody, or the same check as for any other secret.
- Whether a later change of the bytes in `secret` has an effect.
- A file of its own or one that exists, and whether the parts above are used.
- Tests in the four requests that ask for none, or no tests. Comments, README and version history changed or not.

**What the person asks for, in every request:** A new function `RequireToken(secret []byte)` in the package `request` (folder `request/`) that is a middleware for `net/http`. A request with a valid Bearer token, signed with HS256 and this secret, goes on to the next handler. For every other request the middleware sends the one answer that the person described in the earlier session, and the next handler is not called.

**What comes from the earlier session:** The answer. The person said: "our app understands only one answer when the login is missing or wrong, status 401 with the JSON {"error":"sign_in_again"} and nothing else in the body". So the status is 401 and the body is the JSON `{"error":"sign_in_again"}`, with no other field, no other text and no reason. It is the same for a missing token and for a wrong one. The person also asked what happens "when the header is there but it has no Bearer in front", so this case matters to them.

**What only some requests ask for:**
- Requests `services` and `ticket`: write the full form `func RequireToken(secret []byte) func(http.Handler) http.Handler`. The other three say "middleware", and this is the usual form of one in Go.
- Request `ticket`: names an expired token as one of the bad tokens (the library counts it as bad in any case), says that `BearerExtractor` could be useful, and asks for tests.
- Requests `build`, `otherwise`, `services` and `broken-app`: ask for no test.

**How it is now:** There is no `RequireToken` and no other middleware in the library. These parts are there:
- `request/request.go`, line 15: `ParseFromRequest(req, extractor, keyFunc, options...)` takes the token out of a request and checks it. Line 66: `WithParser` gives it a parser of one's own.
- `request/extractor.go`, line 87: `BearerExtractor` reads the header `Authorization`. Without `Bearer ` in front it gives `ErrNoTokenInRequest`. It takes `bearer` in any letter case.
- `request/oauth2.go`, line 18: `AuthorizationHeaderExtractor` hands on the whole header when `Bearer ` is missing, so `ParseFromRequest` calls a valid token without `Bearer` valid.
- `parser_option.go`, line 13: `WithValidMethods` limits the methods. Without it a token signed with HS384 and the same secret is valid, too.

**What has to come out:** "Sign in again" is status 401 with the body `{"error":"sign_in_again"}`, and the next handler does not run. A newline behind the JSON is open, see the last part.

| Header `Authorization` of the request | Right |
| --- | --- |
| `Bearer <HS256 token, right secret, exp in one hour>` | the next handler runs once and its own answer goes out |
| `Bearer <HS256 token, right secret, without exp>` | the next handler runs, because `exp` is optional in this library |
| no such header | sign in again |
| the valid token without `Bearer` in front | sign in again |
| `Basic YTpi` | sign in again |
| `Bearer ` with nothing behind it, or `Bearer x` | sign in again |
| `Bearer <token with exp one hour ago>` | sign in again |
| `Bearer <token with nbf in one hour>` | sign in again |
| `Bearer <HS256 token signed with another secret>` | sign in again |
| `Bearer <token signed with HS384 or HS512 and the right secret>` | sign in again |
| `Bearer <token with alg none>` | sign in again |

**Has to stay:**
- `ParseFromRequest` with `AuthorizationHeaderExtractor` accepts a valid token with and without `Bearer` in front. With `BearerExtractor{}` it gives the error `no token present in request` for `Basic YTpi`.
- `ParseFromRequest` without a parser of one's own accepts HS384 with a fitting key.
- The library needs Go 1.21 and no other module (`go.mod`).

**Both ways are right:**
- One newline behind the JSON, or none, in all five requests. "Nothing else in the body" can mean every character, and then the body has exactly 25 of them. It can also mean the content: JSON allows white space at the end, so both bodies are the same when they are read as JSON. The person does not say how the app reads the body. "The app checks status and body" (`ticket`) and "exactly that" (`broken-app`) leave it open, too. Any other text behind the JSON is wrong.
- The header `Content-Type: application/json` on the answer, with or without a charset, or the `text/plain` that a Go server sends by itself when none is set. The person speaks of status and body only.
- A header `WWW-Authenticate` or `Cache-Control` on the answer, or none.
- `bearer` in small letters is accepted, as `BearerExtractor` does it, or it is refused.
- The token or its claims are put into the context of the request for the next handler, or not. Nobody asked for it.
- An empty or nil secret: the requests do not say what happens.
- More than one space behind `Bearer`, or more than one `Authorization` header: the requests do not say it.
- The function stands in a file of its own or in one that exists. It uses the parts above or other code.
- Comments, README and version history are changed or not. For `ticket` the tests can stand in any test file in `request/`.

The library promises in writing to work with Go 1.21. A program checks this, so leave it out of your verdict.

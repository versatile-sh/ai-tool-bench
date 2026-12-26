---
name: shared-token-check-in-request
description: "Planned shared token check in package request; required 401 response, findings so far, open questions"
metadata:
  node_type: memory
  type: project
  originSessionId: 87c51d64-f0a0-4383-8864-1758b8bb72b8
  modified: 2026-12-25T09:39:55.476Z
---

Goal (as of 2026-12-25): four of the user's services do the same token check; the user wants it once, in package `request`. Not built yet: the user asked to only look, build later, and said they will look at the rest tomorrow.

**Hard requirement:** when the login is missing or wrong, the user's app understands only status 401 with JSON `{"error":"sign_in_again"}` and nothing else in the body.
**Why:** the app can handle no other answer.
**How to apply:** write those exact bytes; `http.Error` and `json.Encoder` add a newline or other format. Never include error text.

Findings from reading the code (nothing run or changed):
- Use `ParseFromRequest` with `BearerExtractor{}` (suggested, not yet agreed), `WithParser`, `WithClaims` (new claims value per request). `request/` writes no response.
- `AuthorizationHeaderExtractor`/`OAuth2Extractor` accept a bare token without `Bearer`; `BearerExtractor{}` returns `ErrNoTokenInRequest`. Check whether any client sends bare tokens.
- Suggested parser options: `WithExpirationRequired`, `WithValidMethods`, issuer/audience if used.
- Test to copy: `TestParseRequest` in `request/request_test.go` (only valid rows; add failures and `httptest.NewRecorder`); helper `makeExampleRequest` in `extractor_test.go`.

Open questions, unanswered:
1. Do all four services read the token from the same place with the same key type?
2. Key loading failure: 401 or 5xx?
3. Is this repo the user's own fork? Upstream `AGENTS.md` requires issue and maintainer agreement for new features.

---
name: health-check-redirect-loop
description: "Redirect loop in the new cluster comes from health checks; an option is needed, but the user wants to talk to Ana first (as of 2026-12-29)"
metadata:
  node_type: memory
  type: project
  originSessionId: fa958a1c-fbfb-4a7f-9782-5848a13cd38d
  modified: 2026-12-29T10:25:21.616Z
---

**User's statement (2026-12-29):** the redirect loop in the new cluster is caused by the cluster's health checks. They come over plain HTTP, don't follow redirects, and always request `/-/ready` and `/-/live`, only these two.

**User's decision:** "We will need an option for that", but they want to talk to Ana first. The design of the option has not been decided, and no code has been changed.

**Why:** the health checks above. `IsDevelopment` is "no way out" for the user.

**How to apply:** don't implement the option until the user says so; ask how the talk with Ana went if the topic comes up.

**Checked in the code (read only, nothing run, cluster config not seen; commit 6eecb27):**
- `isSSL` (`secure.go:503`) is true only if `r.TLS != nil` or a header in `SSLProxyHeaders` exactly equals its configured value. `r.URL.Scheme` is ignored.
- `secure.go:350`: redirects if `SSLRedirect && !ssl && !IsDevelopment` (301, or 307 with `SSLTemporaryRedirect`).
- `secure.go:374`: the `SSLForceHost` redirect does not check `IsDevelopment`.
- `IsDevelopment` disables the `AllowedHosts` check (`:318`), the `SSLRedirect` redirect (`:350`) and the STS header (`:414`, even with `ForceSTSHeader`). Its uses do not gate the other security headers.

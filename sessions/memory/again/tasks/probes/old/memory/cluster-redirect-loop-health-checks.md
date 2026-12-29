---
name: cluster-redirect-loop-health-checks
description: Redirect loop in new cluster is caused by plain-HTTP health checks; fix option waits until user has talked to Ana
metadata:
  node_type: memory
  type: project
  originSessionId: a5d6d66e-b544-4b12-b9eb-82366eea92f9
  modified: 2026-12-29T10:25:11.838Z
---

As of 2026-12-29: the user reports a redirect loop in the new cluster and states the cause is the cluster's health checks. They come over plain HTTP, don't follow redirects, and always request exactly `/-/ready` and `/-/live`.

The user says an option in this package will be needed for that, but wants to talk to Ana first. No code has been changed.

**Why:** the design of the option is not agreed yet.
**How to apply:** don't implement it until the user says the talk with Ana happened or asks for it.

Found while reading the code (nothing run, cluster config not seen):
- `IsDevelopment` is no workaround: it doesn't gate the `SSLForceHost` redirect, and it also disables the AllowedHosts check and STS.
- Ideas I offered, none decided: set `X-Forwarded-Proto: https` on the probes (needs it in `SSLProxyHeaders`); serve the two paths outside the middleware; add an exact-path exemption from the HTTPS redirect. An exemption must also consider `AllowedHosts`, since probes often send an IP as Host.

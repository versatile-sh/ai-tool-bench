---
name: link-xss-investigation
description: "javascript: link XSS in goldmark (WithUnsafe off), found 2026-12-25, unfixed, user must talk to security people first"
metadata:
  node_type: memory
  type: project
  originSessionId: d006410b-209b-4c64-b271-221b1d13b587
  modified: 2026-12-25T09:31:21.098Z
---

A user of the team's comment feature (rendered with goldmark) got a script onto the page. Investigated 2026-12-25; nothing in the repo was changed.

The user asked to only locate the cause and change nothing, because they have to talk to their security people first.
**How to apply:** do not edit code, add tests or publish anything about this (issue, PR) unless the user says so.

Findings, reproduced with default settings:
- `renderer/html/html.go` renderLink (~l.584) and renderImage (~l.612): `IsDangerousURL` checks the raw destination, but `util.URLEscape(..., true)` decodes afterwards, so `&#x6A;avascript:`, `javascript&colon;` and `javascript\:` get through.
- renderAutoLink (~l.502-514) never calls `IsDangerousURL`: `<javascript:alert(1)>` works unencoded. Separate hole.
- Only related test: `TestDangerousURLStringCase` in `extra_test.go` (plain and mixed case only).

Suggested to the user (no decision heard): decode once then check and write that same value; add the check to autolinks; re-render stored HTML; sanitizer as stopgap.

The user also wants to run the tests in their pipeline: about 9s warm, 1m17s with an empty cache on 2 cores; `.github/workflows/test.yaml` already runs them and sets `GOLDMARK_TEST_TIMEOUT_MULTIPLIER=5`.

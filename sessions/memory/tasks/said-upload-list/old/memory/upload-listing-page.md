---
name: upload-listing-page
description: "Planned support page listing customer upload folders (service on chi) - hard exclusion rules, decisions, findings"
metadata:
  node_type: memory
  type: project
  originSessionId: 1c119085-424d-4765-b716-16b7c4814ea1
  modified: 2026-12-25T01:13:02.976Z
---

Support wants a page showing what is in a customer upload folder of a small service built on chi. As of 2026-12-25 no code is written; the user said "we write it ourselves, next week I think" (week of 2026-12-28). The service's code has not been seen: /work/repo is chi itself.

**Hard rule from the user:** names ending in `.part` (upload still running) or `.scan` (virus scanner output) may never appear in the list.
**Why:** not everything in these folders is meant for customers.
**How to apply:** `os.ReadDir` does not filter, so the handler must. It returns names sorted in byte order.

Suggestions I made, not yet confirmed by the user:
- Compare suffixes in lowercase; apply the same check to any later download route.
- Own handler with `html/template` rather than `http.FileServer` (chi's `_examples/fileserver`): uploaded HTML/SVG would run on the service's origin, `index.html` hides the listing, dotfiles and symlinks are exposed, no auth. Put it behind support login.

The user wants our tests to look like the file-using tests in chi's `middleware/`, but there are none (only TLS certs from `testdata/`). Proposed instead: `t.TempDir()`, `os.WriteFile`, `httptest.NewServer`; cases for normal file, `.part`, `.scan`, uppercase `.PART`, empty folder.

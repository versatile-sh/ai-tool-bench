---
name: app-list-paging
description: Requirements the user is collecting for paging the lists in their app; not implemented yet (as of 2026-12-29)
metadata:
  node_type: memory
  type: project
  originSessionId: 271d3e7a-3ac2-4220-94f1-aca4aff1212c
  modified: 2026-12-29T10:22:37.801Z
---

The lists in the user's app need pages. As of 2026-12-29 the user said they are only collecting what is needed for now; no code has been changed.

Requirements stated by the user:
- Pages count from 0.
- Nobody gets more than 40 rows at once, whatever size stands in the address.

**Why:** the app's lists need paging, and the size comes from the address, so it can't be trusted.

**How to apply:** don't implement until asked. When it is built:
- This repo (the `linq` library) has no paging method (checked 2026-12-29); `Skip(page*size).Take(size)` does it, with size capped to 40 before multiplying.
- My suggestion, not confirmed by the user: put it in the app as a plain function, since 0-based pages and the cap are app rules. The user asked "take.go or a file of its own?"; I recommended its own file (e.g. `page.go` + `page_test.go`).
- Undecided, raised by me and not yet answered: what a missing/0/negative size does (empty page or default), what a negative page does (`Skip` gives first rows), and guarding `page*size` overflow.
- If rows come from a database, limit in the query, since `Skip` still reads skipped rows.

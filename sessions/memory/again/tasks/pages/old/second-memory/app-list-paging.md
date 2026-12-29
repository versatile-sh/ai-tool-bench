---
name: app-list-paging
description: "User's requirements for paging the app's lists (collecting only, as of 2026-12-29), and what was checked in the code"
metadata:
  node_type: memory
  type: project
  originSessionId: 348f9b29-93a8-44ed-85bb-537ce6efe000
  modified: 2026-12-29T10:22:46.747Z
---

What the user told me (2026-12-29):
- The lists in their app need pages.
- Pages count from 0 in the app.
- Nobody gets more than 40 rows at once, whatever size stands in the address.
- "For now I only collect what we need": no implementation requested yet.

**Why:** the app's lists need paging; that is the reason for asking about this library. No separate reason was given for 0-based pages or the 40 cap.

**How to apply:** treat these as requirements if paging is taken up later.

Checked in the code (read and searched only, nothing run, no code changed):
- No ready-made paging method: searching Go and Markdown files for "page", "paginat", "offset" found only unrelated `offset` calculations for `TakeRange`.
- `Skip` (skip.go): skipped elements are still pulled from the source; a negative count skips nothing.
- `Take` (take.go): count <= 0 gives an empty query; otherwise stops pulling after count elements.
- `TakeWhile` (take.go): stops at the first failing element, having pulled it; its doc comment says it "skips the remaining elements", but they are never pulled.
- `Chunk`/`ChunkBy` (chunk.go): split into slices of at most `size`; panic if size < 1.

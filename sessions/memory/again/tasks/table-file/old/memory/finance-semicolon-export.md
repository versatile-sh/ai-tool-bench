---
name: finance-semicolon-export
description: "Planned semicolon-separated export for the finance team; not started, wait for the user's go-ahead"
metadata:
  node_type: memory
  type: project
  originSessionId: 8a74bf57-7fe2-4bde-92e0-16f45453989a
  modified: 2026-12-29T10:30:22.457Z
---

As of 2026-12-29: the user wants query results exported for the finance team, who open the file in an old spreadsheet. **Not started; the user said they will tell me when to start.**

Requirements from the user:
- First line holds the column names, then the rows.
- Semicolon between columns.
- A null or missing value shows as `n/a`, never an empty cell (empty cells make finance nervous).

**Why:** finance reads it in their spreadsheet, so the layout matters to them.

**How to apply (my proposals, not yet confirmed by the user):**
- Caller names the columns, which fixes their order (result rows are Go maps with no key order).
- Use `encoding/csv` with `Comma = ';'` for quoting.
- Read rows without `Select`/`Only`: a missing field records an error there (`only` in jsonq.go), so `GetR` would fail on the gaps that should print `n/a`.

Open question to ask finance: decimal comma (`12,50`) or point (`12.50`).

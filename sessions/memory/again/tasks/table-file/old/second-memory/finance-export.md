---
name: finance-export
description: "Planned semicolon-separated export for the finance team; not started, wait for the user's go-ahead"
metadata:
  node_type: memory
  type: project
  originSessionId: 217107e4-7317-419e-a98a-554b038a9f19
  modified: 2026-12-29T10:30:32.489Z
---

Status on 2026-12-29: not started. The user said they will tell me when we start.

**What the user decided or told me:**
- The export is for the finance team, who open it in their old spreadsheet.
- First a line with the column names, then the rows.
- Semicolon between columns (the spreadsheet wants it).
- A value that is null or missing shows as `n/a`, because an empty cell makes finance nervous.
- The caller names the columns (follows from the key-order point below).

**Checked in the code** (repo state at commit 48e4ac5):

Run in a throwaway test on a copy:
- `Where` on a list returns a list of maps and drops non-map items.
- `Where` on a single object is skipped: the object comes back unfiltered with a nil error.
- `Sort()` on a list of maps left an empty list.
- `Select` of a field that no row has gave an empty list, so the rows themselves disappear.

From reading the source only:
- Rows are Go maps, so neither the source JSON key order nor the `Select` argument order is kept. Row order is kept.
- `only()` in `jsonq.go` (used by `Select` and `Only`) records an error for a missing field and leaves it out of the row, so `GetR` would return that error. A field that is present but null does not error.

---
name: toml-decode-pitfalls
description: "Tested decode behaviour on dates, duplicate keys and unknown keys that is not obvious from the docs"
metadata:
  node_type: memory
  type: reference
  originSessionId: 7765ce49-d040-4b9b-875d-3f778c5f05d9
  modified: 2026-12-25T09:20:31.975Z
---

Tested with temporary tests on 2026-12-25 (commit 9a57315):

- Date-only value becomes `time.Time` at local midnight. The offset is fixed at program start (`internal/tz.go`), so dates in the other DST half get the wrong offset.
- A `time.Time` struct field loses the `date-local` marker (re-encodes as full datetime); `map[string]any` keeps it.
- Exact duplicate keys are an error. Keys differing only in case (`a`, `A`) both match one struct field, with a random winner and no error.
- `MetaData.Undecoded()` lists unknown keys, but not ones absorbed by maps or matched case-insensitively.

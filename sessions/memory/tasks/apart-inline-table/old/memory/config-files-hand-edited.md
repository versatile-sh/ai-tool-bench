---
name: config-files-hand-edited
description: "The user's TOML files often contain typing errors; they asked how to detect unknown keys"
metadata:
  node_type: memory
  type: project
  originSessionId: 7765ce49-d040-4b9b-875d-3f778c5f05d9
  modified: 2026-12-25T09:20:29.975Z
---

As of 2026-12-25 the user says people often make typing errors in the TOML file read into their struct. They also asked about date-only values (e.g. 2026-12-24) and duplicate keys.

**Why:** silent acceptance of a mistake in the file is a practical problem for them.

**How to apply:** when advising on decoding, point out silent failure cases, see [[toml-decode-pitfalls]]. No repo code was changed; the questions were answered only, and whether they adopted any suggestion is unknown.

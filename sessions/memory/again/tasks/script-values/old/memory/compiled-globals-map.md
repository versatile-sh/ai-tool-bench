---
name: compiled-globals-map
description: "Wanted: all script globals as a Go map from Compiled; tmp_ and _raw names are private; paused 2026-12-29"
metadata:
  node_type: memory
  type: project
  originSessionId: 7cd6617e-bf32-4c25-a1c4-27b68deee989
  modified: 2026-12-29T10:26:43.932Z
---

The user wants to get all globals of a tengo script at once from `Compiled` as a normal Go map. Their customers write the scripts and the user's side reads the results.

Rule, relied on by script authors: a name that starts with `tmp_` or ends in `_raw` is private to the script and never leaves it.

**State on 2026-12-29:** only discussed, no files changed. The user had said "no changes yet", then paused to finish invoices.

**Findings (from reading code, nothing run):** `Compiled.GetAll()` in `script.go` is the closest existing API. It does not filter private names (neither do `Get` or `IsDefined`). It includes `Script.Add` inputs and script functions, which `Value()` returns as tengo objects, not Go funcs.

**Open, not decided by the user:**
- Whether the privacy rule also covers nested map keys (I had read it as variable names only).
- Whether functions, including ones nested in maps or arrays, are left out of the map.

I had suggested a new method on `Compiled` that applies the rule itself, leaving `GetAll` unchanged; the user has not approved it.

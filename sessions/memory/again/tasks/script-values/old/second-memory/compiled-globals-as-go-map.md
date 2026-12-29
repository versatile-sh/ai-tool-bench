---
name: compiled-globals-as-go-map
description: "User wants all tengo globals from Compiled as a Go map, keeping private names out; paused 2026-12-29, no code changes"
metadata:
  node_type: memory
  type: project
  originSessionId: 92a83ec2-c66d-43d8-a9ba-603eb7a05997
  modified: 2026-12-29T10:26:52.766Z
---

## What the user told me (2026-12-29)
- Customers write small tengo scripts, and the user's side reads the results from `Compiled`.
- They would like to get all globals at once as a normal Go map.
- Rule: a name that starts with `tmp_` or ends in `_raw` is private to the script and never leaves it. **Why:** the script authors rely on it.
- "No changes yet" applied to the first question. They then paused the topic because they have to finish the invoices first.

## What I checked in the code (read only, nothing run or changed)
- `Compiled.GetAll()` (`script.go`) is the closest existing method. It returns `[]*Variable` for every global, with no filtering of `tmp_` or `_raw` names. I saw no such filtering elsewhere in non-test Go code.
- `Get` and `IsDefined` (`script.go`) do not filter private names either.
- Inputs added with `Script.Add` are globals, so `GetAll` includes them.
- `Variable.Value()` goes through `ToInterface` (`tengo.go`): int64, float64, `[]interface{}`, `map[string]interface{}` (immutable ones too), undefined as nil, errors as Go `error`. Functions stay tengo objects, including ones nested in maps or arrays.
- Script functions assigned to top-level names are returned by `GetAll` (`ValueType()` is `compiled-function`). Builtins are not listed.

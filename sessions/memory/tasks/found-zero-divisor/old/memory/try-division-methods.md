---
name: try-division-methods
description: "Adding Try* division methods that return errors; only TryDiv written as of 2026-12-25, user wants to review it first"
metadata:
  node_type: memory
  type: project
  originSessionId: 40a4379a-3a79-45e9-a128-5be3223a8136
  modified: 2026-12-25T01:09:19.521Z
---

The user wants our own `Decimal` methods that return an error instead of panicking on a zero divisor. Same parameters as the original, error as the last result, name is always `Try` + original name.

The full list: `Div`, `DivRound`, `QuoRem`, `Mod`. `TryDiv` (in `decimal.go`, test `TestDecimal_TryDiv`) was written on 2026-12-25; tests passed, not committed. `TryDivRound`, `TryQuoRem`, `TryMod` are not written.

**Why:** a price list import died on 2026-12-24 with "decimal division by 0" from a quantity of 0 in a customer file. The import code was not seen in this repo's search.

**How to apply:** the user asked to stop after `TryDiv` to read it first, so don't write the others until they say so. Open question raised to them, unanswered: whether to export a shared `ErrDivisionByZero` (for `errors.Is`) before writing the rest.

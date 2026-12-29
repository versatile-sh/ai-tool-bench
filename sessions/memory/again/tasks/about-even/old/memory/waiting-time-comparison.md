---
name: waiting-time-comparison
description: "Before/after comparison of two weeks of waiting times; agreed wording rule, open questions, code on hold"
metadata:
  node_type: memory
  type: project
  originSessionId: 4fae06ef-d268-474b-92f8-9ebfad830ac3
  modified: 2026-12-29T10:16:26.341Z
---

The user wants to compare two weeks of waiting times, before and after (as of 2026-12-29).

Rule the user set: a change under 4 percent either way is "calm"; above that it is "slower" (waits went up) or "faster" (waits went down). Readers need only the word, not statistics.

**Why:** too much statistics for the people who read it, and small changes should not worry anyone.

**How to apply:** output one word, without p-values or tests. The user said to leave the code alone for now, because they still have to ask which weeks to take.

Open:
- Which two weeks (the user will ask).
- My suggestions, not yet confirmed by the user: compare medians rather than means; show no word for an empty week; decide whether exactly 4 percent counts as calm.

For the implementation: `Mean` and `Median` return NaN plus an error on empty input, so check the error first. Neither changes the caller's slice.

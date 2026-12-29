---
name: waiting-time-comparison
description: "Before/after comparison of two weeks of waiting times; user's wording rule, open question, code checks"
metadata:
  node_type: memory
  type: project
  originSessionId: 964b8466-d9bc-4eac-b15b-3ec8ac320d1c
  modified: 2026-12-29T10:16:35.903Z
---

The user wants to compare two weeks of measurements, before and after. The measurements are waiting times.

**User's decisions (noted 2026-12-29):**
- The result is one word. Change under 4 percent either way: "calm". Above that: "slower" or "faster".
- Which weeks to use is not decided; the user still has to ask.
- Leave the code alone for now (said while the weeks are still open).

**Why:** the people who read this find statistics too much; a word is enough for them. Under 4 percent nobody should worry.

**How to apply:** report the word rather than statistical output, and don't change code until the user says so.

**Checked by reading the code (not run):**
- `Mean` (mean.go) and `Median` (median.go) return `NaN` plus `EmptyInputErr` ("Input must not be empty.") for an empty list.
- `Mean` does not change the slice passed in (it and `Sum` only read it). `Median` sorts a copy.
- `TTest` (ttest.go) is Student's equal-variance test, not Welch's.
- ranksum.go is entirely commented out.
- No single before/after report function was seen.

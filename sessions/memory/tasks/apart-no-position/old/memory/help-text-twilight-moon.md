---
name: help-text-twilight-moon
description: User needs help text for their page on SunCalc twilight times; state of the README note and moon phase answer
metadata:
  node_type: memory
  type: project
  originSessionId: 709eb410-7061-44e3-a20d-1a450e6360b8
  modified: 2026-12-25T09:22:00.904Z
---

As of 2026-12-25 the user is writing a help text for "our page" explaining `dusk`, `nauticalDusk` and `night` from `getTimes`.

**Why:** they expect the next person to ask the same question, so they had a short note added to README.md below the sunlight times table.

**How to apply:**
- That README note was left uncommitted; check `git status` / `git log` for its current state.
- Suggested help text was given in chat only (not saved to a file): sun 6° / 12° / 18° below horizon = end of civil / nautical / astronomical evening twilight; values are `null` when the sun doesn't get that low.
- They also asked about `getMoonIllumination().phase`: 0.5 is full moon; for names use `Math.round(phase * 8) % 8`.

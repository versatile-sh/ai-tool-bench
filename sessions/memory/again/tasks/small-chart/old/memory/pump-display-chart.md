---
name: pump-display-chart
description: "One-line chart for pump controller display, waiting on user's okay before building (as of 2026-12-29)"
metadata:
  node_type: memory
  type: project
  originSessionId: 4a60a2b4-2dac-4475-a911-35845d6858c5
  modified: 2026-12-29T10:27:53.699Z
---

The user wants a chart on the one-line text display of their pump controllers, one character per value. The display font only distinguishes four signs, low to high: `_ - = #`, and nothing else.

**Status (2026-12-29):** not to be built yet. The user said they need the okay for the display first and will write again when they have it. Nothing in the repo was changed.

**Found:** nothing in this library (asciigraph) draws a single-line chart. `Plot`/`PlotMany` are multi-row with a Y axis, and `CharSet` picks symbols by line shape, not value. It would take a small own function splitting the range into four equal bands.

**Open, to ask once the okay is there:**
- Scale: fixed limits (my recommendation, e.g. normal operating limits, clamping outliers to `_`/`#`) or lowest-to-highest of the shown values. Not decided.
- How a missing value should look (possibly a blank). Not decided.

Mock-up given for the approval, scaled 2..10: values `3 4 9 6 2 4 5 8 5 10 2 7 2 5 6` -> `_-#=_--#-#_=_-=`

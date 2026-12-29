---
name: pump-display-single-line-chart
description: One-line chart for pump controller display; do not build until the user has the display okay; what was checked in the library
metadata:
  node_type: memory
  type: project
  originSessionId: f4848e72-9f57-4c27-92dc-d7f4e973c91c
  modified: 2026-12-29T10:28:04.438Z
---

The user wants a chart on the one-line text display of their pump controllers, one character per value. Only four signs can be told apart in that font, low to high: `_ - = #` and nothing else (reason: the font is awful).

The user said not to build it yet, **why:** they need the okay for the display first. As of 2026-12-29 they are waiting for it and will write again when they have it.

**How to apply:** write no code for this until the user says the okay is there.

Checked in the code (2026-12-29), nothing changed in the repo:
- Nothing in the library draws a single-line chart. `Plot`/`PlotMany` (`asciigraph.go`) add a Y axis with labels and draw over rows; `CharSet`/`SeriesChars` (`options.go`) swap line-shape symbols, not symbols by value. From reading the code, `Height(1)` still gives at least two rows for a varying series (not run).
- The user asked how `Plot` finds highest and lowest: `minMaxFloat64Slice` (`utils.go:12`) loops from +Inf/-Inf, skips NaN, panics on an empty slice. `PlotMany` takes the overall min/max across series. `LowerBound`/`UpperBound` only widen the range. With `Width` set, data is interpolated before this step.

---
name: ticket-state-machine-text-format
description: "User wants state machines as text in tickets, in a fixed form read by a support team script; closest existing visualizer and the gaps"
metadata:
  node_type: memory
  type: project
  originSessionId: 282b86c2-a5ab-4e96-8def-eb1c9c11d785
  modified: 2026-12-29T10:29:01.333Z
---

The user wants to put the state machines of this repo into tickets as text. The form is fixed because a script of the support team reads it: first a line `now: <current state>`, then every transition on its own line like `closed --open--> opened` (source, event, target).

**Why:** a script parses it, so near-matches are not enough.

**How to apply:** As of 2026-12-29 no visualizer produces this form. The closest is `VisualizeForMermaidWithGraphType(fsm, StateDiagram)`: it has an extra `stateDiagram-v2` header, `[*] --> X` (filled from the current state) instead of `now: X`, `src --> dst: event` lines, and four-space indentation. Its order is stable (sorted by source, then event).

On 2026-12-29 the user only asked for information and said there was nothing to write that day; no code was changed. Whether to add a visualizer or convert the Mermaid output has not been decided.

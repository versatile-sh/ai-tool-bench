---
name: ticket-state-machine-text-format
description: User wants state machines as text in tickets in a fixed form a support script reads; what was checked in the visualizers (2026-12-29)
metadata:
  node_type: memory
  type: project
  originSessionId: aba0cad5-8eaa-4c70-80b5-f916f1cf7cf7
  modified: 2026-12-29T10:29:12.223Z
---

**What the user told me (2026-12-29):** they want to put their state machines as text into the tickets. The form is fixed: first a line `now: closed` (the state the machine is in), then every transition on its own line like `closed --open--> opened`.

**Why:** a script of the support team reads it.

**Scope that day:** they asked only which visualizer is closest and said there was nothing to write today. No code was changed.

**How to apply:** keep to that form exactly for any ticket output.

**Checked by reading the code (nothing was run):**
- No visualizer produces the form as is. Closest is `VisualizeForMermaidWithGraphType(fsm, StateDiagram)` in `mermaid_visualizer.go` (also `VisualizeWithType` with `MERMAID` or `MermaidStateDiagram`).
- Its differences: extra `stateDiagram-v2` header; current state written `[*] --> closed`; transitions written `src --> dst: event`; lines after the header indented four spaces.
- Mermaid flowchart uses IDs (`id0`) in transitions; Graphviz `Visualize` marks the current state only with a red color attribute.
- Transition order is stable: `getSortedTransitionKeys` in `visualizer.go` sorts by source state, then event (alphabetical, not declaration order).
- The `[*] -->` line is filled from `fsm.current`, not the initial state, so it holds the value needed for `now:`.

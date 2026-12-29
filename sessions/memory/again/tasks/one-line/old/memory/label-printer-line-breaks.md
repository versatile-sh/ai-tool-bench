---
name: label-printer-line-breaks
description: "Line-break rules for texts sent to the user's label printer; to be done once the printer arrives"
metadata:
  node_type: memory
  type: project
  originSessionId: 2d232d97-6842-4732-af78-2e2eef350c36
  modified: 2026-12-29T10:21:23.921Z
---

The user sends texts to a label printer that takes one line of HTML, so line breaks must go.

- The printer's break marker is `[br]` (square brackets), with no spaces around it.
- Nothing at the very end: a break after the last line pushes out an empty label.
- Not to be done yet: as of 2026-12-29 the printer had not arrived.

**Why:** these are the printer's constraints as the user described them.

**How to apply:** this repo (the `he` library) has no line-break handling; `he.escape` passes `\r` and `\n` through, so it needs a separate step. Suggested in chat, never run or added to the repo:

```js
const toLabel = (text) =>
  he.escape(text.replace(/[\r\n]+$/, '')).replace(/\r\n|\r|\n/g, '[br]');
```

Open points with that snippet: a break followed by trailing spaces (`"a\n "`) still leaves a final `[br]`; a literal `[br]` in the input passes through and the printer will probably treat it as a break.

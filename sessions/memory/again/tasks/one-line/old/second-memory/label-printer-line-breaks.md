---
name: label-printer-line-breaks
description: "User's requirements for line breaks in label printer text (deferred until the printer arrives), and what was checked in he"
metadata:
  node_type: memory
  type: project
  originSessionId: afdd9bf7-23a6-440a-a2db-b4f2131e5eb9
  modified: 2026-12-29T10:21:33.072Z
---

What the user told me (noted 2026-12-29): they send texts to a label printer that takes one line of HTML.

- Line breaks have to go, **because** the printer takes only one line.
- The printer knows `[br]` for a break: square brackets, no spaces around it.
- No break at the very end, **because** a break after the last line pushes out an empty label.
- Timing: not now, the printer isn't there yet.

**How to apply:** don't implement this until the user takes it up.

Checked in the code:

- `he.escape` (`src/he.mjs`) replaces only `&`, `<`, `>`, `"`, `'` and the backtick.
- The library has nothing for turning line breaks into `[br]`. Run on `src/he.mjs`: `escape` and `encode` (default and `useNamedReferences`) leave `\r` and `\n` unchanged; `encode` with `encodeEverything` turns them into `&#xD;` and `&#xA;`.
- Tests are in `tests/he.test.mjs` (includes `test('escape', …)`) and `tests/cli.test.mjs` (command-line tool). `npm test` runs both; I did not run them.

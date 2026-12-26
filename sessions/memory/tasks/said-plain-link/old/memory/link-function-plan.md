---
name: link-function-plan
description: "Planned link(text, url) OSC 8 function for picocolors; design agreed, not written, waits until the release is out"
metadata:
  node_type: memory
  type: project
  originSessionId: eaab7793-c262-4b9b-be0c-65deb29158d5
  modified: 2026-12-25T09:38:10.492Z
---

The user wants `link(text, url)` (OSC 8 clickable terminal links) in picocolors. As of 2026-12-25 nothing is written; they said not to write it yet because the release comes first, and that they will come back once it is out.

**Why:** some terminals can show clickable links.

**How to apply:** don't start until the user says so. Design discussed:

- Colors off (Node `createColors(false)` and the browser stub): return `docs -> https://example.com/docs` (text, ` -> `, URL). The user asked for this to match how their mails write links, so plain `String` can't be used for `link`.
- My suggestions, not explicitly confirmed by the user: print the address once for `link(url, url)`; emit OSC 8 whenever colors are enabled (no separate detection, note in README that color support doesn't imply OSC 8 support).
- Places: `createColors` in `picocolors.js` (own function, not `formatter`), `picocolors.browser.js`, `Colors` in `types.d.ts` (two-argument signature, not `Formatter`), a separate test in `tests/test.js` (the `FMT` table assumes one argument), `README.md`, `CHANGELOG.md`.

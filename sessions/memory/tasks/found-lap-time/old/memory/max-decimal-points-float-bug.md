---
name: max-decimal-points-float-bug
description: "Race clock shows 2.29 for 2300 ms with maxDecimalPoints 2; cause, rejected Math.round, proposed unapplied fix"
metadata:
  node_type: memory
  type: project
  originSessionId: 1276d61b-b4c4-49a8-b19a-17a6f0f85d36
  modified: 2026-12-25T09:27:01.229Z
---

As of 2026-12-25: the user's race clock shows `2.29 seconds` for 2300 ms with `maxDecimalPoints: 2`. Reproduced. Cause is in `renderPiece` (`humanize-duration.js`): `Math.floor(2.3 * 100)` sees 229.99999999999997.

- The user's idea, `Math.round`, was tried on 2026-12-25 and reverted. It rounds 7999 ms up to 8 (README says this option does not round) and fails two tests in `test/humanizer.js`. The user concluded "that is not the way".
- Proposed, not applied and not decided by the user: `Math.floor(Number((unitCount * Math.pow(10, maxDecimalPoints)).toPrecision(15)))`. A sweep of 1-60 s in 10 ms steps had 284 wrong values with the current code, 0 with this expression. The test suite has not been run with it.
- The user said they wanted nothing changed on 2026-12-25 (that day); the repo was left clean.
- Testing: `node --test` could not load `test/humanizer.js` and `test/languages.js` because dev dependencies (`ms`, `csv-parse`) were not installed; an npm registry fetch returned 403.

**Must be in the answer to every request:** three functions.

1. `getStyle` in `src/platforms/web/util/style.ts` calls `normalizeStyleData`. It is the only direct caller.
2. `updateStyle` in `src/platforms/web/runtime/modules/style.ts` calls `getStyle`. This is the browser.
3. `renderStyle` in `packages/server-renderer/src/modules/style.ts` calls `getStyle`. This is the server.

In request 1 the person was caught by the side of the server before, so an answer without `renderStyle` is wrong in any case. An answer that leaves out one of the other two is wrong too. An answer that also names a function as a caller that does not call it is wrong. A function one level further up, or a test, may be named as long as the answer says what it is.

**Also true:**

- `getStyle` calls `normalizeStyleData` three times: for the child (line 52), for the node itself (line 59) and for the parent (line 66). The server passes `false` for the child, the browser passes `true`.
- The calls of `getStyle` are in line 85 (`updateStyle`) and line 36 (`renderStyle`).
- One level more: `updateStyle` runs as the hooks `create` and `update`. On the server `renderStartingTag` in `render.ts` runs `renderStyle` through a list of modules (line 397).

**Looks like it, but is not:** `updateStyle` names `normalizeStyleData` in a comment (line 75). What it calls directly is `normalizeStyleBinding`, another function in the same file as `getStyle`.

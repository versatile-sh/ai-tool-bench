**Must be in the answer to every request:** two functions, both in `src/core/instance`.

1. `initEvents` in `events.ts`
2. `updateChildComponent` in `lifecycle.ts`

An answer that leaves one of them out is wrong. An answer that also names a function as a caller that does not call it is wrong. A function one level further up, or a test, may be named as long as the answer says what it is.

**Also true:**

- The calls are in line 18 (`initEvents`) and line 325 (`updateChildComponent`).
- When it happens: `initEvents` runs once, when the component is made. It makes the call only when the parent gave listeners. `updateChildComponent` runs each time the parent is drawn again.
- One level more: `Vue.prototype._init` in `init.ts` calls `initEvents` (line 63). The hook `prepatch` in `src/core/vdom/create-component.ts` calls `updateChildComponent` (line 58).
- `updateComponentListeners` gives the work to `updateListeners`. On an update it passes the old listeners too, so the same one is not attached twice there.

**Looks like it, but is not:** `updateListeners` is called by `updateComponentListeners` and does not call it. `updateDOMListeners` is for events of plain elements.

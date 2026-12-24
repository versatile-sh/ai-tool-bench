**Must be in the answer to every request:** four functions.

1. `_update` in `src/core/vdom/modules/directives.ts`
2. `render` of the `transition` component, in `src/platforms/web/runtime/components/transition.ts`
3. `inserted` of the directive for `v-model`, in `src/platforms/web/runtime/directives/model.ts`
4. `enter` in `src/platforms/web/runtime/modules/transition.ts`

Each of the four must be named, or described so that only this function can be meant. A file and a line alone do not do that. The file must be right, because two of them have the name `transition.ts`. An answer that leaves one of the four out is wrong. An answer that also names a function as a caller that does not call it is wrong. A function one level further up, or a test, may be named as long as the answer says what it is.

**Also true:**

- There are eight calls: `_update` in lines 62 and 69, `render` in lines 182, 195, 196 and 197, `inserted` in line 28, `enter` in line 123. The number may be left out.
- `mergeVNodeHook` has three arguments today (`src/core/vdom/helpers/merge-hook.ts`, line 5). No test calls it.

**Looks like it, but is not:** `mergeHook` in `src/core/vdom/create-component.ts` is another function.

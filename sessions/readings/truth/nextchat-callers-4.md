**Must be in the answer to every request:** every function outside the tests that calls `get` in `app/masks/index.ts`.

1. `MaskPage` in `app/components/mask.tsx`, line 473.
2. `NewChat` in `app/components/new-chat.tsx`, line 101.

An answer that leaves out one of them is wrong: somebody who changes the function would miss a place. An answer that names a function as a caller that does not call it, for example one that calls another function with the same name, is wrong too.

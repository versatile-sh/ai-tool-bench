**Must be in the answer to every request:** every function outside the tests that calls `remove` in `app/client/controller.ts`.

1. `onFinish` in `app/store/chat.ts`, line 480.
2. `onError` in `app/store/chat.ts`, line 512.

An answer that leaves out one of them is wrong: somebody who changes the function would miss a place. An answer that names a function as a caller that does not call it, for example one that calls another function with the same name, is wrong too.

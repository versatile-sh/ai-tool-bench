**Must be in the answer to every request:** every function outside the tests that calls `warn` in `app/src/helpers/loggingHelper.ts`.

1. `saveAppArgs` in `app/src/components/mainWindow.ts`, line 178.
2. `inferFlashPath` in `app/src/helpers/inferFlash.ts`, line 88.

An answer that leaves out one of them is wrong: somebody who changes the function would miss a place. An answer that names a function as a caller that does not call it, for example one that calls another function with the same name, is wrong too.

**Also true:**

- Calls of `log.warn` belong to the logging library and are not calls of this function.

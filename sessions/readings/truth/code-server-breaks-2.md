**Must be in the answer to every request:** two functions.

1. `makeEditorSessionManagerServer` in `src/node/vscodeSocket.ts` calls `EditorSessionManager.addSession`. The call stands in the handler of the address `/add-session`.
2. `createApp` in `src/node/app.ts` calls `makeEditorSessionManagerServer`.

An answer that leaves one of them out is wrong. An answer that also names a function as a caller that does not call it is wrong. A function one level further up, or a test, may be named as long as the answer says what it is.

**Two readings of the second level:** `makeEditorSessionManagerServer` only registers the handler. It runs when a request to `/add-session` arrives. So an answer that also names the sender is right: the changed VS Code (`patches/store-socket.diff`, line 55) and, in tests, `EditorSessionManagerClient.addSession`. An answer with only the sender and without the two functions is wrong.

**Two methods have this name, for request 2:** `addSession` of `EditorSessionManagerClient` is in the same file (line 188). Only tests call it, in `test/unit/node/cli.test.ts`. An answer may say so or leave it out, but it must cover the one of `EditorSessionManager`.

**Also true:**

- The calls are in `vscodeSocket.ts`, line 62, and `app.ts`, line 98. The method is in line 90.
- One level more: `src/node/main.ts` calls `createApp` (line 173).
- Tests in `vscodeSocket.test.ts` call `addSession` directly. They may be named or left out.

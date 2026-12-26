**Must be in the answer to every request:** every function outside the tests that calls `resolveGuestCWD` in `tabby-local/src/wslPath.ts`.

1. `TerminalService.openTab` in `tabby-local/src/services/terminal.service.ts`, line 41.
2. `Session.start` in `tabby-local/src/session.ts`, line 103.
3. `selfCheck` in `tabby-local/src/wslPath.ts`, line 12, 13, 14, 15.

An answer that leaves out one of them is wrong: somebody who changes the function would miss a place. An answer that names a function as a caller that does not call it, for example one that calls another function with the same name, is wrong too.

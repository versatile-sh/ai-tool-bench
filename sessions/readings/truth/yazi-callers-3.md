**Must be in the answer to every request:** every function outside the tests that calls `QuitOpt.from_action` in `yazi-core/src/app/quit.rs`.

1. `QuitForm.from_action` in `yazi-parser/src/app/quit.rs`, line 20.
2. `CloseForm.from_action` in `yazi-parser/src/mgr/close.rs`, line 16.

An answer that leaves out one of them is wrong: somebody who changes the function would miss a place. An answer that names a function as a caller that does not call it, for example one that calls another function with the same name, is wrong too.

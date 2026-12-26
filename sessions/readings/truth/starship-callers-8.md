**Must be in the answer to every request:** every function outside the tests that calls `Painted.ansi_strings` in `src/painted.rs`.

1. `Painted.escaped_for` in `src/painted.rs`, line 50.
2. `Painted.fmt` in `src/painted.rs`, line 229.

An answer that leaves out one of them is wrong: somebody who changes the function would miss a place. An answer that names a function as a caller that does not call it, for example one that calls another function with the same name, is wrong too.

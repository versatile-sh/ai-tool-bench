**Must be in the answer to every request:** every function outside the tests that calls `FormatElement.get_variables` in `src/formatter/model.rs`.

1. `Vec.get_variables` in `src/formatter/model.rs`, line 52.
2. `VariableHolder.get_variables` in `src/formatter/model.rs`, line 61.

An answer that leaves out one of them is wrong: somebody who changes the function would miss a place. An answer that names a function as a caller that does not call it, for example one that calls another function with the same name, is wrong too.

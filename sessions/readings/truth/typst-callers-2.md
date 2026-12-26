**Must be in the answer to every request:** every function outside the tests that calls `eval_string` in `crates/typst-eval/src/lib.rs`.

1. `evaluate_expression` in `crates/typst-cli/src/eval.rs`, line 146.
2. `retrieve` in `crates/typst-cli/src/query.rs`, line 77.

An answer that leaves out one of them is wrong: somebody who changes the function would miss a place. An answer that names a function as a caller that does not call it, for example one that calls another function with the same name, is wrong too.

**Also true:**

- `show_math` in `bibliography.rs` and `eval` in `foundations/mod.rs` reach it through the table of routines. Naming them is right and helpful.

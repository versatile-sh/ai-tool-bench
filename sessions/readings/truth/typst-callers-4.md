**Must be in the answer to every request:** every function outside the tests that calls `Label.repr` in `crates/typst-library/src/foundations/label.rs`.

1. `eval_markup` in `crates/typst-eval/src/markup.rs`, line 70.
2. `Selector.repr` in `crates/typst-library/src/foundations/selector.rs`, line 321.
3. `Value.repr` in `crates/typst-library/src/foundations/value.rs`, line 276.
4. `EmptyIntrospector.query_label` in `crates/typst-library/src/introspection/introspector.rs`, line 114.
5. `ElementIntrospector.query_label` in `crates/typst-library/src/introspection/introspector.rs`, line 382, 383.
6. `format_selector` in `crates/typst-library/src/introspection/query.rs`, line 294.
7. `Packed.try_into_radio_button` in `crates/typst-library/src/model/form.rs`, line 740, 748, 753.
8. `FormLabel.resolve_early` in `crates/typst-library/src/model/form.rs`, line 1501, 1508.

An answer that leaves out one of them is wrong: somebody who changes the function would miss a place. An answer that names a function as a caller that does not call it, for example one that calls another function with the same name, is wrong too.

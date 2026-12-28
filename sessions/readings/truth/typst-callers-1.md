**Must be in the answer to every request:** every function outside the tests that calls `to_sk_color_u8` in `crates/typst-render/src/paint.rs`.

1. `TextGradientSampler.sample` in `crates/typst-render/src/paint.rs`, line 65.
2. `render_outline_glyph` in `crates/typst-render/src/text.rs`, line 145.

An answer that leaves out one of them is wrong: somebody who changes the function would miss a place. An answer that names a function as a caller that does not call it, for example one that calls another function with the same name, is wrong too.

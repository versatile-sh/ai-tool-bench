**Must be in the answer to every request:** every function outside the tests that calls `PluginInstance.call` in `crates/typst-library/src/foundations/plugin.rs`.

1. `Plugin.call` in `crates/typst-library/src/foundations/plugin.rs`, line 318.
2. `Plugin.transition` in `crates/typst-library/src/foundations/plugin.rs`, line 337.

An answer that leaves out one of them is wrong: somebody who changes the function would miss a place. An answer that names a function as a caller that does not call it, for example one that calls another function with the same name, is wrong too.

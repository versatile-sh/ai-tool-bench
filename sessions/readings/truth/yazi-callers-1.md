**Must be in the answer to every request:** every function outside the tests that calls `Demand.build` in `yazi-fs/src/engine/demand.rs`.

1. `access` in `yazi-plugin/src/fs/fs.rs`, line 68.
2. `Demand.open` in `yazi-vfs/src/engine/demand.rs`, line 43, 47, 48, 50.

An answer that leaves out one of them is wrong: somebody who changes the function would miss a place. An answer that names a function as a caller that does not call it, for example one that calls another function with the same name, is wrong too.

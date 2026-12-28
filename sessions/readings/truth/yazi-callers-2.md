**Must be in the answer to every request:** every function outside the tests that calls `Random.read` in `yazi-fs/src/engine/random.rs`.

1. `Random.add_fields` in `yazi-fs/src/engine/random.rs`, line 33.
2. `copy_default` in `yazi-vfs/src/engine/copier/copier.rs`, line 146.
3. `RwFile.read_at` in `yazi-vfs/src/engine/rw_file.rs`, line 52.

An answer that leaves out one of them is wrong: somebody who changes the function would miss a place. An answer that names a function as a caller that does not call it, for example one that calls another function with the same name, is wrong too.

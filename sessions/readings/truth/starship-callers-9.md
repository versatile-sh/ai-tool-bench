**Must be in the answer to every request:** every function outside the tests that calls `discover_repo_root` in `src/modules/vcs.rs`.

1. `module` in `src/modules/fossil_branch.rs`, line 20.
2. `module` in `src/modules/fossil_metrics.rs`, line 20.
3. `module` in `src/modules/hg_branch.rs`, line 34.
4. `module` in `src/modules/pijul_channel.rs`, line 19.
5. `module` in `src/modules/vcs.rs`, line 18, 19, 20, 21.

An answer that leaves out one of them is wrong: somebody who changes the function would miss a place. An answer that names a function as a caller that does not call it, for example one that calls another function with the same name, is wrong too.

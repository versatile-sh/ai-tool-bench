**Must be in the answer to every request:** every function outside the tests that calls `Group.render` in `src/output/render/groups.rs`.

1. `named` in `src/output/render/groups.rs`, line 76, 79.
2. `unnamed` in `src/output/render/groups.rs`, line 89, 90.
3. `primary` in `src/output/render/groups.rs`, line 101.
4. `secondary` in `src/output/render/groups.rs`, line 114.
5. `overflow` in `src/output/render/groups.rs`, line 121.
6. `Table.display` in `src/output/table.rs`, line 494.

An answer that leaves out one of them is wrong: somebody who changes the function would miss a place. An answer that names a function as a caller that does not call it, for example one that calls another function with the same name, is wrong too.

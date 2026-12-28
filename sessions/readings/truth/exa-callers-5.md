**Must be in the answer to every request:** every function outside the tests that calls `Render.make_table` in `src/output/grid_details.rs`.

1. `Render.find_fitting_grid` in `src/output/grid_details.rs`, line 150.
2. `Render.make_grid` in `src/output/grid_details.rs`, line 220.

An answer that leaves out one of them is wrong: somebody who changes the function would miss a place. An answer that names a function as a caller that does not call it, for example one that calls another function with the same name, is wrong too.

**Must be in the answer to every request:** every function outside the tests that calls `Table.row_for_file` in `src/output/table.rs`.

1. `Render.add_files_to_table` in `src/output/details.rs`, line 250, 251.
2. `Render.find_fitting_grid` in `src/output/grid_details.rs`, line 152, 153.

An answer that leaves out one of them is wrong: somebody who changes the function would miss a place. An answer that names a function as a caller that does not call it, for example one that calls another function with the same name, is wrong too.

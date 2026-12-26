**Must be in the answer to every request:** every function outside the tests that calls `Dir.files` in `src/fs/dir.rs`.

1. `Exa.print_dirs` in `src/main.rs`, line 233.
2. `Render.add_files_to_table` in `src/output/details.rs`, line 303.

An answer that leaves out one of them is wrong: somebody who changes the function would miss a place. An answer that names a function as a caller that does not call it, for example one that calls another function with the same name, is wrong too.

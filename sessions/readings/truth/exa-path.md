**Must be in the answer to every request:** `render`, `add_files_to_table`, `to_dir`, `read_dir`, in this order.

1. `Render.render` in `output/details.rs` calls `add_files_to_table` (lines 175 and 182).
2. That calls `file.to_dir` (line 260).
3. `File.to_dir` calls `Dir::read_dir` (`fs/file.rs`, line 168).

An answer that says every listed directory is read this way is wrong.

**Also true:**

- This way is only taken for the tree view, when a file is a directory and the depth limit is not reached.

**Looks like it, but is not:** `fs::read_dir` of the standard library is inside `Dir::read_dir` and is another function.

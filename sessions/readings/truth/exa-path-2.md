**Must be in the answer to every request:** `points_to_directory`, `link_target`, `reorient_target_path`, `Dir.join`, in this order.

1. `File.points_to_directory` calls `link_target` (`fs/file.rs`, line 152).
2. `link_target` calls `reorient_target_path` (line 256).
3. That calls `dir.join` (line 224), which is `Dir.join` in `fs/dir.rs`.

An answer that takes `parent.join` or `self.path.join` for `Dir.join` is wrong: those are joins of the standard library.

**Also true:**

- `Dir.join` is only used for a relative link target of a file that has a parent directory.

**Must be in the answer to every request:** `attributes` and `symlink_attributes` of `Path`, `add_files_to_table` and `file_has_xattrs`.

1. `attributes` and `symlink_attributes` in `src/fs/feature/xattr.rs` call `list_attrs`.
2. `add_files_to_table` (`output/details.rs`, line 235) and `file_has_xattrs` (`output/grid_details.rs`, line 305) call `attributes`.

An answer that leaves out `file_has_xattrs` is wrong: the grid view would break.

**Also true:**

- `list_attrs` and these methods exist for macOS and Linux only. Other systems return an empty list.
- Nothing calls `symlink_attributes`.

**Looks like it, but is not:** `File.attributes` in `fs/file.rs` is another method and does not read extended attributes.

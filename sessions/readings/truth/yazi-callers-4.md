**Must be in the answer to every request:** every function outside the tests that calls `FileRef.borrow` in `yazi-fs/src/file/file_ref.rs`.

1. `SpotLock.try_from` in `yazi-core/src/spot/lock.rs`, line 27.
2. `PreviewLock.try_from` in `yazi-core/src/tab/preview_lock.rs`, line 26.
3. `File.try_from` in `yazi-fs/src/file/file_ref.rs`, line 25.
4. `FileIter.visit_range` in `yazi-fs/src/files/file_iter.rs`, line 59, 71.
5. `Splatter.visit_hovered` in `yazi-fs/src/splatter/splatter.rs`, line 72.
6. `get` in `yazi-plugin/src/theme/icon.rs`, line 12.
7. `Utils.file_cache` in `yazi-plugin/src/utils/cache.rs`, line 26.
8. `Utils.preview_code` in `yazi-plugin/src/utils/preview.rs`, line 19.
9. `FetchStatus.from_lua_multi` in `yazi-runner/src/fetcher/state.rs`, line 16.

An answer that leaves out one of them is wrong: somebody who changes the function would miss a place. An answer that names a function as a caller that does not call it, for example one that calls another function with the same name, is wrong too.

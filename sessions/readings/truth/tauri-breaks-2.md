**Must be in the answer to every request:** three functions call `get_capabilities`, all paths below `crates/`.

1. `build` in `tauri-build/src/acl.rs`
2. `context_codegen` in `tauri-codegen/src/context.rs`
3. `generate_allowed_commands` in `tauri-utils/src/acl/build.rs`

Five functions call these:

4. `try_build` in `tauri-build/src/lib.rs` calls `build`
5. `CodegenContext::try_build` in `tauri-build/src/codegen/context.rs` calls `context_codegen`
6. `generate_context` in `tauri-macros/src/context.rs` calls `context_codegen`
7. `Builder::try_build` in `tauri-plugin/src/build/mod.rs` calls `generate_allowed_commands`
8. `main` in `tauri/build.rs` calls `generate_allowed_commands`

`build` also calls `generate_allowed_commands`. The cache is only safe with every place, so an answer that leaves one of the eight out is wrong. Three have the name `try_build`, so the file or the type must be named. An answer that also names a function as a caller that does not call it is wrong. A function one level further up, or a test, may be named as long as the answer says what it is.

**Two readings of "the examples of the build script" in request 1:** the examples are one level further up. `examples/api/src-tauri/build.rs` calls `tauri_build::try_build`, and so do the examples in the documentation of `tauri-build/src/lib.rs`. An answer may name them as a further level or leave them out.

**Also true:**

- The calls of `get_capabilities` are in the lines 467, 394 and 481. Those of the second level are in the lines 742, 137, 163, 194 and 372.
- Further up: the macro `generate_context` in `tauri-macros/src/lib.rs`, and `try_build` in `tauri-build/src/lib.rs`, which also calls that of `CodegenContext`.

**Looks like it, but is not:** `Builder::try_build` in `crates/tauri/src/plugin.rs` makes a plugin while the app runs.

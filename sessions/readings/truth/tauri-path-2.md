**Must be in the answer to every request:** the two functions between them, in this order.

1. `setup` in `crates/tauri-cli/src/dev.rs`
2. `start` in `crates/tauri-cli/src/dev/builtin_dev_server.rs`

The whole way is `command_internal`, `setup`, `builtin_dev_server::start`, `watch`. The first and the last one may be left out. An answer that leaves out one of the two, or puts them in the wrong order, is wrong. An answer that puts a function into the way that is not on it is wrong.

**Also true:**

- The calls are in `dev.rs`, lines 124 and 248, and in `builtin_dev_server.rs`, line 56. `watch` is in line 250.
- For the wrong folder in request 2: `setup` takes it from `frontend_dist` in the configuration and makes the path absolute, and `start` does the same once more. `watch` gets the folder as it is.
- `watch` starts a thread of its own. The library that watches the files runs in it.

**Looks like it, but is not:** the method `.watch(...)` inside `watch` (line 258) belongs to the library. After `setup`, `command_internal` calls `interface.dev`. That watches the code of the app, not the folder of the pages.

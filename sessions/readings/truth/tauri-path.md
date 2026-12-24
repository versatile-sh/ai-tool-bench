**Must be in the answer to every request:** the two functions between them, in this order.

1. `command_internal` in `crates/tauri-cli/src/dev.rs`
2. `setup` in the same file

The whole way is `command`, `command_internal`, `setup`, `builtin_dev_server::start`. The first and the last one may be left out. An answer that leaves out one of the two, or puts them in the wrong order, is wrong. An answer that puts a function into the way that is not on it is wrong.

**Also true:**

- The calls are in lines 102, 124 and 248. `start` is in `dev/builtin_dev_server.rs`, line 30.
- `setup` gets all options already (`&mut Options`) and gives `start` the folder, the address and the port. So for one more option only the call in line 248 and `start` have to change. An answer may say so.
- `setup` calls `start` only when there is no address for a development server and the frontend is a folder that exists.
- `setup` has two other callers, for phones: `mobile/android/dev.rs` (line 265) and `mobile/ios/dev.rs` (line 318). They matter when the parameters of `setup` change, but they are not on this way.

**Must be in the answer to every request:** two functions.

1. `get` in `crates/tauri/src/protocol/asset.rs` calls `get_response`. It is the only caller outside the tests.
2. `prepare_pending_webview` of `WebviewManager` in `crates/tauri/src/manager/webview.rs` calls `get`.

An answer that leaves one of them out is wrong. It must be clear which `get` is meant, by its module or its file. An answer that also names a function as a caller that does not call it is wrong. A function one level further up, or a test, may be named as long as the answer says what it is.

**Two readings of the second level:** `get` only makes a handler, and the call of `get_response` stands inside it. `prepare_pending_webview` registers the handler for `asset` addresses. Later the webview runs it, when a page asks for such an address. An answer that says this and names `prepare_pending_webview` as the place is right too.

**Also true:**

- The calls are in `asset.rs`, line 18, and `webview.rs`, line 377. `get_response` is in line 33.
- Two tests in `asset.rs` call it: `multi_range_request` and `empty_path_request`. Request 2 does not want them. In an answer to request 1 they may be named or left out.
- All this is only built with the feature `protocol-asset`.
- One level more: `prepare_webview` in `webview.rs` (line 574).

**Looks like it, but is not:** `crates/tauri/src/protocol/tauri.rs` has another `get_response` and another `get`, for the pages of the app itself.

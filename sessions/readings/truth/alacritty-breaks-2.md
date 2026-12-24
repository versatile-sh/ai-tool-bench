**Must be in the answer to every request:** eight functions, all in `alacritty/src`. Three call `create_gl_context`:

1. `WindowContext::initial` in `window_context.rs`. Its caller is `Processor::create_initial_window` in `event.rs`.
2. `WindowContext::additional` in `window_context.rs`. Its caller is `Processor::create_window` in `event.rs`.
3. `Display::make_current` in `display/mod.rs`. Its callers are `Display::process_renderer_update`, `Display::draw` and the `drop` of `Display`, all in the same file.

The first two are for a new window, the third one is for a lost context. Request 1 needs both, so an answer that leaves one of the eight out is wrong. For the last one "`Drop` for `Display`" is right too. An answer that also names a function as a caller that does not call it is wrong. A function one level further up, or a test, may be named as long as the answer says what it is.

**Also true:**

- The calls are in `window_context.rs`, lines 114 and 154, and in `display/mod.rs`, line 579. The second level: `event.rs`, lines 158 and 186, and `display/mod.rs`, lines 758, 836 and 1465.
- `create_gl_context` is in `renderer/platform.rs`, line 107.
- `drop` cannot get another parameter, because the language calls it itself. An answer may say so.
- No test calls any of them.

**Looks like it, but is not:** the library for OpenGL has a method `make_current` too. `Display::new` calls that one (`display/mod.rs`, line 436), and so does `Display::make_current` itself. So `Display::new` is no caller of `Display::make_current`. The method `create_window` of the event loop (`display/window.rs`, line 186) is another one than that of `Processor`.

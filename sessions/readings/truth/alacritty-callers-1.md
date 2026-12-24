**Must be in the answer to every request:** two functions, both in `alacritty_terminal/src/tty/unix/mod.rs`.

1. `new`, which opens the terminal
2. `Pty::on_resize`

An answer that leaves one of them out is wrong. It must be clear which `new` is meant, by its module or its file. An answer that also names a function as a caller that does not call it is wrong. A function one level further up, or a test, may be named as long as the answer says what it is.

**Also true:**

- The calls are in line 201 and line 422. The method belongs to the trait `ToWinsize` (line 433) and is written for `WindowSize` (line 438).
- One level more: `WindowContext::new` in `alacritty/src/window_context.rs` calls `tty::new` (line 201), with the size of the display at the start. The person of request 2 did not ask for this.
- No test calls it.

**Looks like it, but is not:** on Windows the size goes another way. `on_resize` in `tty/windows/conpty.rs` changes a `WindowSize` into a `COORD` and does not call `to_winsize`.

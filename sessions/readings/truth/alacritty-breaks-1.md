**Must be in the answer to every request:** four functions, all in `alacritty/src`.

1. `Options::override_config` in `cli.rs` calls `log_level`. Its caller is `after_loading` in `config/mod.rs`.
2. `initialize` in `logging.rs` calls `log_level`. Its caller is `alacritty` in `main.rs`.

An answer that leaves one of the four out is wrong. The function `alacritty` has the name of the program, so it must be clear that the function in `main.rs` is meant. An answer that also names a function as a caller that does not call it is wrong. A function one level further up, or a test, may be named as long as the answer says what it is.

**Also true:**

- The calls of `log_level` are in `cli.rs`, line 101, and `logging.rs`, line 65. The calls of the second level are in `config/mod.rs`, line 164, and `main.rs`, line 141.
- Two tests in `cli.rs` (lines 447 and 457) call `Options::override_config` too. Request 2 does not want them. In an answer to request 1 they may be named or left out.
- One level more: `load` and `reload` in `config/mod.rs` call `after_loading`, and `main` calls `alacritty`.

**Looks like it, but is not:**

- `log_level` is also the name of a field, in `config/debug.rs`. `alacritty` reads this field in `main.rs`, line 167. That is no call of the method.
- `ParsedOptions` has its own `override_config` (`cli.rs`, line 381). `Options::override_config` calls it, but it does not call `log_level`.

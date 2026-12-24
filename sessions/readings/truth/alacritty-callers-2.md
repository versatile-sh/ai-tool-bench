**Must be in the answer to every request:** two functions, both in `alacritty/src/config/mouse.rs`.

1. `default` of `MouseBindings`
2. `deserialize` of `MouseBindings`

Both have the name of a method that many types have, so the type or the file must be named. An answer that leaves one of them out is wrong. An answer that also names a function as a caller that does not call it is wrong. A function one level further up, or a test, may be named as long as the answer says what it is.

**Also true:**

- The calls are in line 23 and line 34. `default_mouse_bindings` is in `alacritty/src/config/bindings.rs`, line 419.
- `deserialize` gives the list to `deserialize_bindings`, together with the entries of the user.
- For the constant in request 1: the function returns a new `Vec` each time, and both callers keep it or change it. An answer need not say this.
- No test calls it.

**Looks like it, but is not:** `default_key_bindings` in the same file is for the keys and has other callers.

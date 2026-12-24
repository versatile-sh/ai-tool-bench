**Must be in the answer to every request:** two methods of `Gui`, both in `pkg/gui/layout.go`.

1. `onFocusLost`
2. `onFocus`

An answer that leaves one of them out is wrong. An answer that also names a function as a caller that does not call it is wrong. A function one level further up, or a test, may be named as long as the answer says what it is.

Request 1 asks where it is called. So for that request the place of each call is enough: the file with the line, or with the code of the call. The name of the function may be missing there.

**Also true:**

- The calls are in line 45 (`onFocusLost`) and line 55 (`onFocus`). `focusPointInView` is in line 118 of the same file. No test calls it.
- One level more: `getFocusLayout` calls both of them (lines 19 and 20), when another view gets the focus.
- `onFocusLost` calls it for the view that loses the focus, so that its chosen line can still be seen in a very short window.
- `focusPointInView` only does something for the panels with a list. It calls `Refocus` of the panel. The main panel, which request 2 names, has no such list.

**Looks like it, but is not:** `FocusY` and `FocusPoint` are other functions.

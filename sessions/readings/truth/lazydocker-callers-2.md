**Must be in the answer to every request:** three functions.

1. `formatBinding` in `pkg/cheatsheet/generate.go`
2. `getBindings` in `pkg/gui/options_menu_panel.go`
3. `handleCreateOptionsMenu` in `pkg/gui/options_menu_panel.go`

An answer that leaves one of them out is wrong. An answer that also names a function as a caller that does not call it is wrong. A function one level further up, or a test, may be named as long as the answer says what it is.

Request 2 asks where it is used. So for that request the place of each call is enough: the file with the line, or with the code of the call. The name of the function may be missing there.

**Also true:**

- The calls are in `generate.go`, line 75, and in `options_menu_panel.go`: lines 16, 30 and 34 (`getBindings`, twice in line 34) and line 57 (`handleCreateOptionsMenu`, in the small function inside it).
- `GetKey` is in `pkg/gui/keybindings.go`, line 21. The comment above it names it too and has to change with it. No test calls it.
- One level more: `handleCreateOptionsMenu` also calls `getBindings`. `formatSections` in the cheat sheet calls `formatBinding`.

**Looks like it, but is not:** the field `Key` of a `Binding` is read in other places without this function.

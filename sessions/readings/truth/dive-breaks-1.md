**Must be in the answer to every request:** two functions, both in `cmd/dive/cli/internal/ui/tui/app`.

1. `extract` in `extract.go` calls `extractFile`. It is the only direct caller.
2. `onFileTreeViewExtract` of the `controller`, in `controller.go`, calls `extract`.

An answer that leaves one of them out is wrong. An answer that also names a function as a caller that does not call it is wrong. A function one level further up, or a test, may be named as long as the answer says what it is.

**Also true:**

- The calls are in `extract.go`, line 58, and `controller.go`, line 71. `extractFile` is in line 71 of `extract.go`.
- `extract` calls it inside the small function that it gives to `layertree.Walk`.
- Seven tests in `extract_test.go` call `extract`, for example `TestExtract` (line 41). They are on the second level. They may be named or left out.
- One level more: outside the tests nobody calls `onFileTreeViewExtract` by its name. Three tests in `controller_test.go` do. `newController` registers it as a listener (line 46). It runs from the method `extractFile` of `FileTree`.

**Same name, another function:** `FileTree.extractFile` in `cmd/dive/cli/internal/ui/tui/view/filetree.go` (line 323). Both requests name the file `extract.go`, so an answer about the method is wrong. A key press runs that method, it runs the listener, and so it stands above `onFileTreeViewExtract`, not between the two levels.

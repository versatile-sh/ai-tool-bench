**Must be in the answer to every request:** the two functions between them, in this order.

1. `newController` in `cmd/dive/cli/internal/ui/tui/app/controller.go`
2. `NewViews` in `cmd/dive/cli/internal/ui/tui/view/views.go`

The whole way is `newApp`, `newController`, `view.NewViews`, `newLayerView`. The first and the last one may be left out. An answer that leaves out one of the two, or puts them in the wrong order, is wrong. An answer that puts a function into the way that is not on it is wrong.

**Also true:**

- The calls are in `app.go`, line 113, `controller.go`, line 28, and `views.go`, line 25. `newLayerView` is in `cmd/dive/cli/internal/ui/tui/view/layer.go`, line 32.
- Before `newApp` comes `Run` in the same file (line 72).
- `NewViews` makes the other panels too: `newFileTreeView`, `newStatusView`, `newFilterView` and `newDebugView`. They are not on the way.
- `newApp` puts the panels into the layout after that. This is no part of the way either.

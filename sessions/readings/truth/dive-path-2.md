**Must be in the answer to every request:** the two functions between them, in this order.

1. `newApp` in `cmd/dive/cli/internal/ui/tui/app/app.go`
2. `newController` in `cmd/dive/cli/internal/ui/tui/app/controller.go`

The whole way is `Run`, `newApp`, `newController`, `Layer.AddLayerChangeListener`. The first and the last one may be left out. An answer that leaves out one of the two, or puts them in the wrong order, is wrong. An answer that puts a function into the way that is not on it is wrong.

**Also true:**

- The calls are in `app.go`, lines 72 and 113, and in `controller.go`, line 40. `AddLayerChangeListener` is in `view/layer.go`, line 59.
- The listener is `c.onLayerChange`. `newController` also calls `onLayerChange` once itself, right after that, to fill the panels. So the slow work can also come from this call.
- Before `Run` comes `runExplore` in `cmd/dive/cli/internal/ui/explore.go` (line 35).

**Looks like it, but is not:** `NewViews` is called by `newController` too, but it only makes the panels. It does not add the listener. `newTestApp` is only for tests.

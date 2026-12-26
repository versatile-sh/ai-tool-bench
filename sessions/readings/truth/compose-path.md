**Must be in the answer to every request:** `pluginMain`, `RootCommand`, `configCommand`, `runHash`, in this order.

1. `pluginMain` calls `commands.RootCommand` (`cmd/main.go`, line 50).
2. `RootCommand` calls `configCommand` (`cmd/compose/compose.go`, line 681).
3. `configCommand` calls `runHash` (`cmd/compose/config.go`, line 144).

An answer that says `runHash` is called while the command is built is misleading.

**Also true:**

- The call of `runHash` stands in the function that `configCommand` puts into `RunE`. It runs when the user gives the hash option.

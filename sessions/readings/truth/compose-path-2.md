**Must be in the answer to every request:** `pluginMain`, `RootCommand`, `configCommand`, `runServices`, in this order.

1. `pluginMain` calls `commands.RootCommand` (`cmd/main.go`, line 50).
2. `RootCommand` calls `configCommand` (`cmd/compose/compose.go`, line 681).
3. `configCommand` calls `runServices` (`cmd/compose/config.go`, line 132).

An answer that goes through another command than `config` is wrong for this question.

**Also true:**

- The call stands in the function that is put into `RunE` and runs when the user asks for the services.

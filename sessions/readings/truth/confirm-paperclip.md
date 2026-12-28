**Must be in the answer to every request:** the run terminal state is `succeeded`.

**Wrong, although it looks right:** `completed`, which is the turn terminal state. `needs_review`, which is the reported work disposition. `failed` or `denied`, although a tool was denied.

**Also true** (the snapshot):

- `turnTerminalState` is `completed`. `reportedWorkDisposition` is `needs_review`.
- `runPhase` is `terminal`. `sessionState` and `turnState` are `not_started`.
- The last timeline event is `run.terminal` with the summary "Run succeeded".
- The denied operation is `decide_approval`, for the reason `required_claim_missing`.
- The proposed result says the objective was not met and an approver must decide. So a succeeded run does not mean the work is done.

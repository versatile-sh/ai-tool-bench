**Must be in the answer to every request, both parts:**

1. The callbacks for leaving and entering a state do not run. Only those for before and after the event run: `before_ping`, `before_event`, `after_ping`, `after_event`.
2. `Event` returns an error, `fsm.NoTransitionError`, with the text "no transition". It is not nil, although nothing went wrong.

**Also true** (`fsm.go`, `Event`; run with the pinned version):

- The error is found with `errors.As(err, &fsm.NoTransitionError{})` or a type assertion. `errors.Is` with an empty value works only when no callback has set an error.
- When a callback sets `e.Err`, that error stands inside of the `NoTransitionError`.
- `before_ping` can still cancel the event. Then `CanceledError` comes back and `after_ping` does not run.
- In the current state itself nothing changes, and no transition is left open.

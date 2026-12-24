**Must be in the answer to every request:** `@@store/INIT`. For request 1 `@@store/` is enough.

**Also true** (`src/utils/actionTypes.ts`):

- Random letters and digits with dots between them follow directly behind it.
- `replaceReducer` sends a type that begins with `@@store/REPLACE`. `combineReducers` tries reducers with `@@store/PROBE_UNKNOWN_ACTION`.
- So `@@store/` finds all actions of redux itself, and `@@store/INIT` finds only this one.
- The original package has `@@redux/INIT`.

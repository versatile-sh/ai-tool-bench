**Must be in the answer to every request:** `closeDestinations` and the two `stop` methods.

1. `ScreenRecording.closeDestinations` calls `end` on each destination (`api/ScreenRecording.ts`, line 125).
2. `stop` of `BidiScreenRecording` and of `CdpScreenRecording` call `closeDestinations`.

An answer that names only one of the two `stop` methods is wrong: recording over the other protocol would break.

**Also true:**

- `end` is a member of the interface `WritableDestination`. Objects that the user passes in must have it, so a change also breaks them.

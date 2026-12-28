**Must be in the answer to every request:** `installUrl`, `downloadFile`, `downloadFileAttempt`, `verify`, in this order.

1. `installUrl` calls `downloadFile` (lines 493 and 576).
2. `downloadFile` calls `downloadFileAttempt` (`httpUtil.ts`, line 334).
3. That calls `verifier.verify` (line 278), a `HashVerifier`.

An answer that says every download is checked is wrong: the verifier exists only when an expected hash is given. A reader would think downloads are safe when they are not.

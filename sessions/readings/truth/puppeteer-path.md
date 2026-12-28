**Must be in the answer to every request:** `installWithProviders`, `installUrl`, `downloadFile`, `isTransientError`, in this order.

1. `installWithProviders` calls `installUrl` (`install.ts`, line 270).
2. `installUrl` calls `downloadFile` (lines 493 and 576).
3. `downloadFile` calls `isTransientError` after a failed try (`httpUtil.ts`, line 341).

An answer that says it is reached on every download is wrong: only a failed one gets there.

**Must be in the answer to every request:** the stage `batching`.

**Wrong, although it looks right:** `structure`. It is close behind and uses far more CPU time, but its duration is shorter. `imports` or `scan`.

**Also true** (the report):

- `batching` took 9169.17 ms, about 9.2 seconds.
- `structure` took 8070.21 ms, `imports` 1172.55 ms and `scan` 783.46 ms.
- The whole run took 19734.69 ms, so batching is a little under half of it.
- `batching` made 37 batches and gave five warnings.
- The run is marked `degraded`. No language model was called.
- The subject had 459 files.

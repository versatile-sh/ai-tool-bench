**Must be in the answer to every request:** 2700 seconds, or 45 minutes.

**Also true** (`terminationGracePeriodSeconds` in the file):

- Kubernetes first runs the `preStop` hook and sends SIGTERM. When the time is over, it kills what is left with SIGKILL. The time of the hook counts, too.
- A pod that is ready earlier is gone earlier.
- The default of Kubernetes is 30 seconds. It does not hold here, because the file names its own number.
- Two pods, one after the other, take up to 90 minutes.

**Must be in the answer to every request:** `module` of `git_metrics`, `get_static_repo_status`, `get_repo_status`, `num_rayon_threads`, in this order.

1. `module` in `src/modules/git_metrics.rs` calls `get_static_repo_status` (line 80).
2. That calls `get_repo_status` (`git_status.rs`, line 318).
3. That calls `num_rayon_threads` (line 411).

An answer that gives the way from start up, through `init_global_threadpool`, answers another question.

**Also true:**

- The status is worked out once and then kept, so later calls do not reach the last steps again.

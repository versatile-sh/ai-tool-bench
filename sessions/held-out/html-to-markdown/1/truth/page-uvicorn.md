**Must be in the answer to every request:** 9 seconds.

**Also true** (the page of the settings):

- `--timeout-keep-alive` changes it, or the variable `UVICORN_TIMEOUT_KEEP_ALIVE`. For a load balancer that waits 60 seconds it has to be more than 60.
- It counts from the last data on a connection that waits for the next request.
- 9 is less than 60, so uvicorn closes first. That fits to the 502.
- The original page has 5 seconds.

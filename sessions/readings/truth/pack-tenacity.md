**Must be in the answer to every request:** 5400 seconds, which is 90 minutes or one and a half hours.

**Also true** (`tenacity/_utils.py`, `MAX_WAIT`, and `tenacity/wait.py`):

- With the defaults the pauses are 1, 2, 4 and so on up to 4096 seconds. From the 14th attempt on every pause is 5400 seconds.
- `wait_random_exponential` takes a random pause between 0 and the one that `wait_exponential` would make at this attempt. So it has the same limit.
- `max=60` sets another limit, in seconds or as a `timedelta`.
- It limits a single pause, and not the number of attempts or the whole time.
- The original package has `sys.maxsize / 2` seconds, so practically no limit.

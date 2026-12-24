**Must be in the answer to every request:** the two methods between them, in this order.

1. `LeIE.calc_time_key`
2. `LeIE.ror`

Both are in `youtube_dl/extractor/leeco.py`. The whole way is `_real_extract`, `calc_time_key`, `ror`, `urshift`. The first and the last one may be left out. An answer that leaves out one of the two, or puts them in the wrong order, is wrong. An answer that puts a function into the way that is not on it is wrong.

**Also true:**

- The calls are in lines 136, 92 and 86. `urshift` is in `youtube_dl/utils.py`, line 6055.
- `ror` calls `urshift` in a loop, once for each step.
- `calc_time_key` gets the time of now. Its result goes into the request to the site as `tkey`.
- A test calls `urshift` directly (`test/test_utils.py`). It is not on this way.

**Looks like it, but is not:** `decrypt_m3u8` of the same class also calculates with bytes, but it does not call `urshift`.

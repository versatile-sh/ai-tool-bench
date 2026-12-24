**Must be in the answer to every request:** three methods of `CBCWatchBaseIE`, all in `youtube_dl/extractor/cbc.py`.

1. `_real_initialize` calls `_cache_device_key`.
2. `_register_device` calls `_cache_device_key`.
3. `_call_api` calls `_register_device`. So does `_real_initialize`, which is a caller of the first and of the second level.

An answer that leaves one of the three out is wrong. An answer that also names a function as a caller that does not call it is wrong. A function one level further up, or a test, may be named as long as the answer says what it is.

**Also true:**

- The calls of the key are in lines 268 and 300. `_register_device` is called in line 256 (`_call_api`) and in line 272 (`_real_initialize`).
- `_real_initialize` has a caller too: `InfoExtractor.initialize` in `extractor/common.py`, line 477. It starts every extractor in this way and knows nothing about the key. An answer may name it or leave it out.
- One level more: `_real_extract` of `CBCWatchVideoIE` (line 372) and of `CBCWatchIE` (line 436) call `_call_api`.
- The key is made from the e-mail address of the login. Without a login all share the key `device`. This can help the person of request 1.

**Looks like it, but is not:** many other extractors have their own `_call_api` and `_real_initialize`. They have nothing to do with this key.

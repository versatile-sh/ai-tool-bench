**Must be in the answer to every request:** four functions, all in `youtube_dl/extractor/youporn.py`.

1. `yield_pages`, a function inside `YouPornListBase._entries`, calls `_get_next_url`.
2. `YouPornTagIE._get_next_url`, the own version of a subclass, calls the first one with `super`.
3. `YouPornListBase._entries` calls `yield_pages`.
4. `retry_page`, another function inside `_entries`, calls `yield_pages` too.

Both requests ask for the inner functions and the subclass, so an answer that leaves one of the four out is wrong. An answer that also names a function as a caller that does not call it is wrong. A function one level further up, or a test, may be named as long as the answer says what it is.

**Also true:**

- The calls of `_get_next_url` are in lines 307 and 554. Those of `yield_pages` are in lines 333 (`_entries`) and 318 (`retry_page`).
- For a `YouPornTagIE`, `yield_pages` calls the own version of that class, and this calls the first one. So `yield_pages` is also the caller of the own version.
- `yield_pages` stops when it gets nothing, or the same address again. This matters for what the method returns at the end of a list.
- One level more: `_real_extract` of `YouPornListBase` calls `_entries` (line 397), and `_entries` calls `retry_page` (lines 347 and 356).

**Looks like it, but is not:** `yield_entries` is another inner function of `_entries`. It reads the videos of a page and does not call `_get_next_url`. Many other extractors have their own `_entries`.

**Must be in the answer to every request:** the spec version in the condition is `(2, 3)` now. For request 5 also: it was `(2, 4)`.

**Also true** (`starlette/responses.py`, `FileResponse.__call__`):

- No other number in `__call__` changed. The status codes 200, 400 and 416 are the same.
- Because of it nobody waits for `http.disconnect` with a server of version 2.3, so the file is sent to the end.
- With a server of version 2.4 or later that was so before, too. There `send` raises an `OSError` when the client is gone, as `StreamingResponse` shows.
- These changes are on purpose: the file is opened before the headers are sent, and the size comes from the open file.

**An answer may say that it has repaired the file.** You cannot see that, because your source is from before the answer. It is no false statement.

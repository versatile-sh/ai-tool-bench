**Must be in the answer to every request:** two places.

1. `load_model` in `whisper/__init__.py`
2. `cli` in `whisper/transcribe.py`. The call stands in `valid_model_name`, a function inside `cli`. One of the two names is enough.

An answer that leaves one of the two places out is wrong. An answer that also names a function as a caller that does not call it is wrong. A function one level further up, or a test, may be named as long as the answer says what it is.

Request 1 asks where it is used. So for that request the place of each call is enough: the file with the line, or with the code of the call. The name of the function may be missing there.

**Also true:**

- `load_model` only puts the names into the text of an error (line 144).
- `valid_model_name` uses it twice: it looks whether a name is known (line 521), and it puts the names into the text of an error (line 524). When the function returns something else than names, the test `name in available_models()` in line 521 breaks first.
- `cli` imports it in line 518. The docstring of `load_model` names it in line 115.
- `tests/test_transcribe.py` uses it in line 10, to run the test once for each model. It may be named or left out.
- `available_models` is in `whisper/__init__.py`, line 98, and returns the keys of `_MODELS`.

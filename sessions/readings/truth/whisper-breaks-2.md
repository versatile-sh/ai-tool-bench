**Must be in the answer to every request:** two functions.

1. `load_model` in `whisper/__init__.py` calls `set_alignment_heads`. It is the only caller.
2. `cli` in `whisper/transcribe.py` calls `load_model`.

An answer that leaves one of them out is wrong. An answer that also names a function as a caller that does not call it is wrong. A function one level further up, or a test, may be named as long as the answer says what it is. In request 2 the person guesses "only the loading of a model and the command line". That is right for the code of the package.

**Also true:**

- The calls are in `whisper/__init__.py`, line 159, and `whisper/transcribe.py`, line 595.
- `load_model` only calls it when there are alignment heads: for the official names, not for an own file with a checkpoint. The packed texts are in `_ALIGNMENT_HEADS` in the same file.
- `cli` is started by `whisper/__main__.py` and by the last line of `transcribe.py`.
- The test `test_transcribe` in `tests/test_transcribe.py` calls `load_model` (line 13). `README.md` and the two notebooks call it too, as examples. They may be named or left out.
- Code of users can call `load_model` as well, because it is public.

**Looks like it, but is not:** the comment in `Whisper.__init__` (`whisper/model.py`, line 278) names `set_alignment_heads`, but it is only a comment. `Whisper.__init__` sets its own default for the heads.

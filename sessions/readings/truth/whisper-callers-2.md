**Must be in the answer to every request:** two methods of `Tokenizer`, both in `whisper/tokenizer.py`.

1. `split_to_word_tokens`
2. `split_tokens_on_spaces`

An answer that leaves one of them out is wrong. An answer that also names a function as a caller that does not call it is wrong. A function one level further up, or a test, may be named as long as the answer says what it is.

**Also true:**

- `split_to_word_tokens` calls it in line 282, for the languages `zh`, `ja`, `th`, `lo`, `my` and `yue`. For all other languages it calls `split_tokens_on_spaces` (line 284), and that one calls `split_tokens_on_unicode` in line 312. So every language goes through it.
- One level more: `find_alignment` in `whisper/timing.py` (line 218) calls `split_to_word_tokens`. So a fault shows up in the word timestamps.
- The test `test_split_on_unicode` in `tests/test_tokenizer.py` calls it too (line 31). It may be named or left out.

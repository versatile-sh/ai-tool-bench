**Must be in the answer to every request:** the two functions between them, in this order.

1. `add_word_timestamps`
2. `find_alignment`

Both are in `whisper/timing.py`. The whole way is `transcribe`, `add_word_timestamps`, `find_alignment`, `dtw`. The first and the last one may be left out. An answer that leaves out one of the two, or puts them in the wrong order, is wrong. An answer that puts a function into the way that is not on it is wrong.

**Also true:**

- `transcribe` calls `add_word_timestamps` in `whisper/transcribe.py`, line 402, only when `word_timestamps` is on. `add_word_timestamps` calls `find_alignment` in line 300, and that calls `dtw` in line 216.
- `dtw` then takes `dtw_cuda` on a CUDA card, or `dtw_cpu`.
- `cli` calls `transcribe`.
- `find_alignment` also calls other functions, such as `median_filter` and `split_to_word_tokens`. They are not on the way to `dtw`.

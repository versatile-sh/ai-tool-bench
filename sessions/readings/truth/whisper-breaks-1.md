**Must be in the answer to every request:** two functions, both in `whisper/timing.py`.

1. `dtw` calls `dtw_cuda`. It is the only direct caller in the package.
2. `find_alignment` calls `dtw`.

An answer that leaves one of them out is wrong. An answer that also names a function as a caller that does not call it is wrong. A function one level further up, or a test, may be named as long as the answer says what it is.

**Two readings:** the person asks for the callers "and the ones above them". Some answers stop at `find_alignment`, others go on to the top. Both are right. Further up are `add_word_timestamps` (calls `find_alignment`, line 300), `transcribe` in `whisper/transcribe.py` (line 402) and `cli` (line 615).

**Also true:**

- The calls are in line 144 (`dtw`) and line 216 (`find_alignment`).
- `dtw` catches `RuntimeError` and `subprocess.CalledProcessError` of `dtw_cuda`, gives a warning and goes on with `dtw_cpu`. Other errors, such as the `AssertionError` for a too long input, are not caught.
- `dtw` only takes `dtw_cuda` when the tensor is on a CUDA card. All of this only runs when word timestamps are on.
- The test `test_dtw_cuda_equivalence` in `tests/test_timing.py` calls `dtw_cuda` directly (line 62). A test may be named or left out.
- `dtw_cuda` uses `dtw_kernel` from `whisper/triton_ops.py`.

**Must be in the answer to every request:** `bench_qwen`, `load_model`, `init_adapter`, `_setup_full_tuning`, in this order.

1. `bench_qwen` in `scripts/bench_qwen.py` calls `load_model` (line 155).
2. `load_model` calls `init_adapter` (`model/loader.py`, line 294).
3. `init_adapter` calls `_setup_full_tuning` (`model/adapter.py`, line 352).

An answer that skips `init_adapter` is wrong.

**Also true:**

- `_setup_full_tuning` runs only when the finetuning type is "full".

**Looks like it, but is not:** `_setup_freeze_tuning` is the branch for another finetuning type.

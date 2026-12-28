**Must be in the answer to every request:** every function outside the tests that calls `check_version` in `src/llamafactory/extras/misc.py`.

1. `_load_single_dataset` in `src/llamafactory/data/loader.py`, line 94, 113.
2. `check_dependencies` in `src/llamafactory/extras/misc.py`, line 114, 115, 116, 117.
3. `try_download_model_from_other_hub` in `src/llamafactory/extras/misc.py`, line 332, 351.
4. `_check_extra_dependencies` in `src/llamafactory/hparams/parser.py`, line 293, 294, 295, 301.
5. `_apply_llama_patch` in `src/llamafactory/model/model_utils/longlora.py`, line 353.
6. `_set_z3_leaf_modules` in `src/llamafactory/model/model_utils/moe.py`, line 37.
7. `configure_quantization` in `src/llamafactory/model/model_utils/quantization.py`, line 129, 134, 137, 147.
8. `patch_config` in `src/llamafactory/model/patcher.py`, line 373, 422, 423.
9. `run_decision` in `src/llamafactory/train/decision/workflow.py`, line 129, 130.

An answer that leaves out one of them is wrong: somebody who changes the function would miss a place. An answer that names a function as a caller that does not call it, for example one that calls another function with the same name, is wrong too.

**Must be in the answer to every request:** `analyze_param`, `create_model_field`, `annotation_is_pydantic_v1`, `is_pydantic_v1_model_class`, in this order.

1. `analyze_param` calls `create_model_field` (`dependencies/utils.py`, line 656).
2. That calls `annotation_is_pydantic_v1` (`utils.py`, line 66).
3. That calls `is_pydantic_v1_model_class` (`_compat/shared.py`, lines 211 and 216).

An answer that skips `annotation_is_pydantic_v1` is wrong.

**Must be in the answer to every request:** the functions that use `_annotation_is_sequence`, directly or through one more function.

1. `field_annotation_is_sequence` (line 75) and `_annotation_is_complex` (line 87) call it, both in `fastapi/_compat/shared.py`.
2. `field_annotation_is_complex`, `field_annotation_is_scalar_sequence`, `is_bytes_sequence_annotation`, `is_uploadfile_sequence_annotation`, `annotation_is_pydantic_v1` and `_get_multidict_value` (in `dependencies/utils.py`) call one of the two.

An answer that leaves out `_annotation_is_complex` or `_get_multidict_value` is wrong: these decide how a request is read.

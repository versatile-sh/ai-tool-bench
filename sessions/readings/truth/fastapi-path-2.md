**Must be in the answer to every request:** `create_body_model`, `is_bytes_sequence_annotation`, `field_annotation_is_sequence`, `_annotation_is_sequence`, in this order.

1. `create_body_model` in `_compat/v2.py` calls `shared.is_bytes_sequence_annotation` (line 441).
2. That calls `field_annotation_is_sequence` (line 165).
3. That calls `_annotation_is_sequence` (line 75).

An answer that goes through the upload file check is another way and does not answer this one, unless that way is also real and said as an extra.

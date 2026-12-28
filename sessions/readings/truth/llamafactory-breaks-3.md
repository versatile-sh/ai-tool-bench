**Must be in the answer to every request:** `find_latest_checkpoint`, `rotate_checkpoints`, `resolve_resume_checkpoint_path` and `save`, all in `v1/core/utils/checkpoint.py`.

1. `find_latest_checkpoint` and `rotate_checkpoints` call `_parse_checkpoint_step` (lines 49 and 60).
2. `resolve_resume_checkpoint_path` calls `find_latest_checkpoint` (line 151).
3. `save` of `TrainingCheckpointCoordinator` calls `rotate_checkpoints` (line 290).

An answer that leaves out `rotate_checkpoints` is wrong: it deletes old checkpoints, so a mistake there loses data.

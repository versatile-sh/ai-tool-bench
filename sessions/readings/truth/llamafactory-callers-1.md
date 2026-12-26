**Must be in the answer to every request:** every function outside the tests that calls `StatefulBuffer.get` in `src/llamafactory/v1/utils/objects.py`.

1. `default_collate_fn` in `src/llamafactory/v1/core/utils/batching.py`, line 134.
2. `PaddingFreeBatcher.generate_batch` in `src/llamafactory/v1/plugins/trainer_plugins/batching.py`, line 193.
3. `DynamicBatcher.generate_batch` in `src/llamafactory/v1/plugins/trainer_plugins/batching.py`, line 239.
4. `DynamicPaddingFreeBatcher.generate_batch` in `src/llamafactory/v1/plugins/trainer_plugins/batching.py`, line 281.

An answer that leaves out one of them is wrong: somebody who changes the function would miss a place. An answer that names a function as a caller that does not call it, for example one that calls another function with the same name, is wrong too.

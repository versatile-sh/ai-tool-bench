**Must be in the answer to every request:** every function outside the tests that calls `SGLangEngine._generate` in `src/llamafactory/chat/sglang_engine.py`.

1. `SGLangEngine.chat` in `src/llamafactory/chat/sglang_engine.py`, line 246.
2. `SGLangEngine.stream_chat` in `src/llamafactory/chat/sglang_engine.py`, line 272.

An answer that leaves out one of them is wrong: somebody who changes the function would miss a place. An answer that names a function as a caller that does not call it, for example one that calls another function with the same name, is wrong too.

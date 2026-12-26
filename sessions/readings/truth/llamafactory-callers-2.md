**Must be in the answer to every request:** every function outside the tests that calls `Formatter.apply` in `src/llamafactory/data/formatter.py`.

1. `Template._encode` in `src/llamafactory/data/template.py`, line 151, 153, 160, 163.
2. `Template._get_jinja_template` in `src/llamafactory/data/template.py`, line 254, 255, 256, 257.
3. `Template._get_ollama_template` in `src/llamafactory/data/template.py`, line 315, 316, 317, 318.
4. `Glm5NextTemplate._encode` in `src/llamafactory/data/template.py`, line 378, 380, 382, 385.
5. `MossVLTemplate._encode` in `src/llamafactory/data/template.py`, line 426, 428, 432, 435.
6. `Llama2Template._encode` in `src/llamafactory/data/template.py`, line 473, 475, 476, 479.
7. `Llama2Template._get_jinja_template` in `src/llamafactory/data/template.py`, line 494, 496, 498, 499.
8. `Qwen38ReasoningTemplate._encode` in `src/llamafactory/data/template.py`, line 638, 643, 647, 650.
9. `Exaone45Template._encode` in `src/llamafactory/data/template.py`, line 986.

An answer that leaves out one of them is wrong: somebody who changes the function would miss a place. An answer that names a function as a caller that does not call it, for example one that calls another function with the same name, is wrong too.

**Also true:**

- Tests call it too, for example `test_qwen38_tool_system_order`. Naming them is right if the answer says that they are tests.

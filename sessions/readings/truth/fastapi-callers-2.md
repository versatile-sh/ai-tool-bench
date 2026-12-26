**Must be in the answer to every request:** every function outside the tests that calls `translate_page` in `scripts/translate.py`.

1. `translate_lang` in `scripts/translate.py`, line 246.
2. `update_outdated` in `scripts/translate.py`, line 395.
3. `add_missing` in `scripts/translate.py`, line 408.

An answer that leaves out one of them is wrong: somebody who changes the function would miss a place. An answer that names a function as a caller that does not call it, for example one that calls another function with the same name, is wrong too.

**Must be in the answer to every request:** every function outside the tests that calls `get_user` in `docs_src/security/tutorial005.py`.

1. `authenticate_user` in `docs_src/security/tutorial005.py`, line 88.
2. `get_current_user` in `docs_src/security/tutorial005.py`, line 130.

An answer that leaves out one of them is wrong: somebody who changes the function would miss a place. An answer that names a function as a caller that does not call it, for example one that calls another function with the same name, is wrong too.

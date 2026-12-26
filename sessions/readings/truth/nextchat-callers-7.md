**Must be in the answer to every request:** every function outside the tests that calls `limitNumber` in `app/store/config.ts`.

1. `speed` in `app/store/config.ts`, line 139.
2. `max_tokens` in `app/store/config.ts`, line 148.
3. `presence_penalty` in `app/store/config.ts`, line 151.
4. `frequency_penalty` in `app/store/config.ts`, line 154.
5. `temperature` in `app/store/config.ts`, line 157.
6. `top_p` in `app/store/config.ts`, line 160.

An answer that leaves out one of them is wrong: somebody who changes the function would miss a place. An answer that names a function as a caller that does not call it, for example one that calls another function with the same name, is wrong too.

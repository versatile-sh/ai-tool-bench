**Has to change, for every request:** the function `throwError` takes `(message, state)`. There are two of them, one in `src/parser/parser.ts` with 56 calls and one in `src/parser/constructor.ts` with 17 calls. All calls follow.

**Has to stay:**

- Every message comes out exactly as before, also those with a `+` or with a `${...}` in them.
- Both functions pass the same values on. In `parser.ts`: `YAMLException.throwAt(state.input.slice(0, state.length), state.position, message, state.filename)`. In `constructor.ts`: `YAMLException.throwAt(state.source, state.position, message, state.filename)`.
- Calls of `YAMLException.throwAt` that do not go through `throwError`.
- The number of arguments. One request says that a third one comes later, so it is too early for it.

**Both ways are right:** a function can take the values that it needs out of the state in its list of parameters, when it passes the same ones on.

**What was tested:** `src` has no new type error, and a small program of ours gets the same results and the same error texts for 24 documents as before. The tests of the project were not run.

**Has to change, for every request:** the type `ComposeErrorHandler` in `src/compose/composer.ts` takes the code first: `(code, source, message, warning)`. Everything of this type follows, 76 places together:

- the function `onError` of the class `Composer`, with its parameters `(code, source, message, warning)`
- the 73 calls of an `onError` of this type in `src/compose`, such as `onError('BAD_INDENT', token, 'some text')`. Many go over several lines. Some have a fourth argument `true`, which makes a warning out of the error. It must not get lost
- the function `_onError` in `src/parse/cst-scalar.ts`. It has this type, so its parameters become `(code, pos, message)`

**Has to stay:**

- Other callbacks with the name `onError` in `src/doc` and `src/schema`. They get only a message, or an offset and a message.
- The callback of `resolveAsScalar` in `src/parse/cst-scalar.ts`. Users of the package write it, and it takes `(offset, code, message)`. So the line `onError(offset, code, message)` inside `_onError` stays.
- Every code, position and message. The tests.

**Both ways are right:**

- `src/compose/resolve-flow-scalar.ts` has a type of its own, `FlowScalarErrorHandler`, with `(offset, code, message)`. It may stay. It may also become `(code, offset, message)` when the function `_onError` of this file and its five calls follow.
- `docs/07_parsing_yaml.md` line 319 says that `resolveAsScalar` takes a `ComposeErrorHandler`. That line may stay, or name what the function really takes, `(offset, code, message)`.

**What was tested:** `src` has no new type error, and a small program of ours gets the same errors and warnings for 21 documents as before. The tests of the project were not run.

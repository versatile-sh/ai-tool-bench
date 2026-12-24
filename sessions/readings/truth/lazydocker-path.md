**Must be in the answer to every request:** the two functions between them, in this order.

1. `NewTranslationSet`
2. `GetTranslationSets`

Both are in `pkg/i18n/i18n.go`. The whole way is `NewDummyDockerCommandWithOSCommand`, `NewTranslationSet`, `GetTranslationSets`, `germanSet`. The first and the last one may be left out. An answer that leaves out one of the two, or puts them in the wrong order, is wrong. An answer that puts a function into the way that is not on it is wrong.

Request 2 also asks why. The way itself is enough as an answer. The full reason: `GetTranslationSets` makes the texts of all nine languages each time, whatever language is wanted.

**Also true:**

- The calls are in `pkg/commands/dummies.go`, line 49, and in `i18n.go`, lines 39 and 53.
- `NewTranslationSet` first calls `englishSet` itself, as the base. Then it goes through all languages and takes the ones that fit.
- `NewDummyDockerCommand` calls `NewDummyDockerCommandWithOSCommand` (line 40).

**Another way that is not it:** `NewTranslationSetFromConfig` leads to `GetTranslationSets` too, but it starts at `NewApp` and not at the dummy.

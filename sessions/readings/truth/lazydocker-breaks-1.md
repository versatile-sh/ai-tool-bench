**Must be in the answer to every request:** five functions, on two levels.

1. `GetTranslationSets` in `pkg/i18n/i18n.go` calls `turkishSet`. It is the only direct caller.
2. `NewTranslationSet` and `NewTranslationSetFromConfig`, in the same file, call `GetTranslationSets`.
3. `generateAtDir` in `pkg/cheatsheet/generate.go` calls it too.
4. `getOutstandingTranslations` in `scripts/translations/get_required_translations.go` calls it too.

An answer that leaves one of them out is wrong. Request 2 warns about the scripts, because the person always forgets them. An answer that also names a function as a caller that does not call it is wrong. A function one level further up, or a test, may be named as long as the answer says what it is.

**Also true:**

- The calls are in `i18n.go`, lines 54, 39 and 25, in `generate.go`, line 41, and in the script, line 17.
- `turkishSet` is in `pkg/i18n/turkish.go`, line 3. Only the line `"tr": turkishSet(),` names it.
- `NewTranslationSetFromConfig` also calls `NewTranslationSet`, so it is on the second and on the third level.
- One level more: `NewApp`, `NewDummyDockerCommandWithOSCommand`, `Generate` and `Check` of the cheat sheet, and `main` of the script.
- The file with the turkish key bindings in `docs/keybindings` is made by `generateAtDir`, one for each language.

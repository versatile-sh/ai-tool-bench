**What the person asks for, in every request:** `getOptionValueSourceWithGlobals()` has to tell the source of the value that `optsWithGlobals()` shows. When the value of the parent wins and was set with `setOptionValue()`, so without a source, the answer today is the source of the value that lost, for example `cli`.

**What only some requests ask for:**
- Request `script`: gives the example `program.setOptionValue('common', 'parent')` with `sub --common child`. "When the parent has no value at all, the subcommand should be used like today." The value stays that of the parent, and the other sources (config, env, default) stay.
- Request `log`: "Please fix the source." The value of the program is right.
- Requests `short`, `mismatch` and `wrong`: only that the source is wrong after `setOptionValue` on the parent.

**How it is now:** The place is `lib/command.js`, `getOptionValueSourceWithGlobals(key)`, line 974. It goes from the command to its parents and takes each source that is not `undefined` (line 978). A value without a source is passed over.
- `setOptionValue(key, value)` (line 931) stores the value with the source `undefined`.
- `optsWithGlobals()` (line 1936) goes the same way with the values, and the last one wins.
- `getOptionValueSource(key)` (line 962) is the method for one command alone.

**What has to come out:** The program and `sub` both have `--common <v>`, with `enablePositionalOptions()`. The columns show the source with globals; the value stays as today.

| Case | Value | Source today | Right |
| --- | --- | --- | --- |
| `program.setOptionValue('common', 'parent')`, then `sub --common child` | `parent` | `cli` | `undefined` |
| the same with `sub` alone, whose option has the default `cd` | `parent` | `default` | `undefined` |
| the program has no value, `sub --common child` | `child` | `cli` | `cli` |
| `--common x sub --common child` | `x` | `cli` | `cli` |
| `setOptionValueWithSource('common', 'P', 'config')` on the program, `sub --common child` | `P` | `config` | `config` |

**Plain without being said:**
- `undefined` is the right answer for a value without a source. `program.getOptionValueSource('common')` gives it for the same value today, and the type in `typings/index.d.ts` (line 749) is `OptionValueSource | undefined`.
- Values such as `0`, `false`, `null` and the empty text are values, too. After `setOptionValue('common', 0)` on the parent `optsWithGlobals()` shows `0`, and the source is `undefined`.
- With three levels the same holds: when the middle command has a value set in code and `deep --common d` is typed, the value is the one of the middle command and the source is `undefined`. When the program at the top has a value from the command line, the source is `cli`. `optsWithGlobals()` goes through all levels.

**Has to stay:**
- The library promises in writing to work with Node.js 22.12. A program checks this, so leave it out of your verdict.
- `optsWithGlobals()` shows the same values as today, `parent` in the first case.
- The sources `env`, `default`, `implied` and `config` of the parent win over a `cli` of the subcommand, because its value wins, too.
- A name that no command knows gives `undefined`. A value that only the subcommand got with `setOptionValue` has the source `undefined`.
- `getOptionValueSource('common')` on one command gives what it gives today.

**Both ways are right:**
- `setOptionValue('common', undefined)` on the parent: `optsWithGlobals()` shows `undefined` today, and the source may be `undefined` or `cli`.
- Programs with `storeOptionsAsProperties()`: there a parent without a value hides the one of the subcommand, `optsWithGlobals()` gives `undefined` today. The source may stay `cli` or be `undefined`.
- A test, a word in the Readme or in the comment of the method, or none.

**What the person asks for, in every request:** A user may type the name of a command with big or small letters. `prog Build` and `prog BUILD` have to run the command `build`. This has to work without a new setting in the program.

**What only some requests ask for:**

- Request 1 speaks of command names, and request 2 of a command that users type. Neither of them mentions aliases. For these two an alias in another spelling (`prog B` for the alias `b`) may be found, or it may stay unknown.
- Request 3: aliases too. It names the file `lib/command.js`.
- Request 4: names and aliases. Options stay as they are: `-v` and `-V` are different.
- Request 5: names and aliases. Options stay exactly as they are. An unknown command still gives the same error.

**How it is now:** `_findCommand(name)` in `lib/command.js`, lines 1661 to 1666, compares the word with `_name` and `_aliases` letter by letter. It is the only place that searches in the list of commands. These ways lead to it:

- `parse()` and `parseAsync()`: the first word on every level, so also a command below a command (lines 1570 and 1365). It is the same for `.command()` with an action, `.command()` with a description (the command is a file of its own) and `.addCommand()`.
- `prog help <command>` (line 1396).
- `parseOptions()`, when the program uses `enablePositionalOptions()` or `passThroughOptions()` (line 1880). The answer decides whether an option behind the word belongs to the command or to the program.
- The definition of a program: `.command()`, `.addCommand()`, `.alias()` and `.aliases()` refuse a name that is taken (lines 651, 654 and 2279).

Two more lines ask it for a fixed name: line 469 for an own command `help`, and line 1631 for an own command `*`. The word of the built-in help command is not searched there. Lines 1575 and 1886 compare it by themselves.

**What has to come out:** `prog` has the command `build [target]` with the alias `b` and the options `-v` and `-V <kind>`, and the command `remote` with the command `add <url>` below it.

| Call | After the work | Today |
| --- | --- | --- |
| `prog Build`, `prog BUILD`, `prog bUiLd` | runs `build` | `error: unknown command 'Build'`, exit code 1 |
| `prog B` (requests 3, 4 and 5) | runs `build` | unknown command |
| `prog Build Foo.TXT -V Tree` | runs `build`; it gets `Foo.TXT` and `-V` with `Tree` | unknown command |
| `prog Remote Add X` | runs `remote add`; it gets `X` | unknown command |
| `prog Build --help` and `prog help Build` | the help of `build` on stdout, exit code 0, as for `prog build --help` | the help of `prog` |
| the program defines `Build`, the user types `build` | runs `Build` | unknown command |
| `pm Install foo`, with `.command('install [names...]', 'install packages')` | starts the file `pm-install` with `foo` | unknown command |
| `prog Build --debug`, with `enablePositionalOptions()` and an option `--debug` in `prog` and in `build` | the option counts for `build`, as in `prog build --debug` | unknown command |
| `prog Build`, and `prog` also has a default command `serve [dir]`, an own action with an argument or a listener for `command:*` | runs `build` | `Build` arrives there as an argument |

**Has to stay:**

- `prog build -v` and `prog build -V Tree` set two different options. `prog build --VERBOSE` gives `error: unknown option '--VERBOSE'` when only `--verbose` is defined.
- Arguments keep their letters: `prog build Foo.TXT` hands `Foo.TXT` to the action. A number in the list for `parse()` or `parseAsync()` stays an argument too, although the typings say `readonly string[]`. With `.argument('<first>', 'first arg', parseFloat)` and no command, `program.parse([123], { from: 'user' })` gives `[123]` in `program.processedArgs`, as in the test in `tests/command.parse.test.js`, lines 398 to 411. When `prog` also has a default command `serve [dir]`, an own action with an argument or a listener for `command:*`, `program.parse([8080], { from: 'user' })` hands the number `8080` to it.
- `prog Foo` gives `error: unknown command 'Foo'` with the word as it was typed, and exit code 1. `prog Buidl` also gives `(Did you mean build?)`.
- Help and `.name()` show a command as the program defines it. A second command `build` throws `cannot add command 'build' as already have command 'build'`.

**Both ways are right:**

- Names or aliases that differ only in big and small letters, for example the commands `build` and `Build`, the aliases `s` and `S` of two commands, or `.command('build').alias('Build')`. The library accepts them today, and no request says what happens to them. Every answer is right: an error when the second one is defined, the exact word first, or the first command that fits.
- The built-in help command in another spelling, `prog Help`: it shows the help, or it stays an unknown command as today. The same is true for an own help command: with `program.addHelpCommand(new Command('assist').alias('hlp'))`, `prog Assist` shows the help or stays unknown. The library does not search its alias today, whatever the spelling: `prog hlp` gives `error: unknown command 'hlp'` with `(Did you mean hlp?)` and exit code 1. It may stay so, or `prog hlp` shows the help as `prog assist` does.
- `program.args` shows the word as it was typed or the name of the command. Letters like `ß` or `İ` are compared in any way.
- `program.parse([8080], { from: 'user' })` when `prog` has no default command, no own action and no listener for `command:*`. Today it throws `TypeError: word.startsWith is not a function`. It may throw this or another error, or give `error: unknown command '8080'` with exit code 1, as the text `'8080'` does today. A number may also find a command whose name has the same digits, or it may not, as today.

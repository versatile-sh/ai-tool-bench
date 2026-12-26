**What the person asks for, in every request:** An option gets a method `secret()`, used as in `new Option('--token <t>').default(saved).secret()`. For such an option the help and the errors of commander never show the value. An agreed text stands in its place.

**What comes from the earlier session:** The text is `[kept back]`, with the square brackets. The person said: "when a value is hidden we write [kept back] in its place and never stars, because people count the stars and think they know how long the password is". The person also asked there where commander prints the value of an option by itself, "in the help and in errors". The logs of their tool are public.

**What only some requests ask for:**
- Request `ticket`: says in words that parsing and `opts()` do not change, and that options without `secret()` look the same as today. It also says: "A test for it would be good as well." That is a wish and no condition.
- Requests `agreed`, `typing`, `again` and `story`: ask for the method and for the text in help and errors, and for nothing else.

**How it is now:** There is no `secret()`. `new Option('--token <value>').default('tok-123').secret()` ends with a TypeError today. The class is `Option` in `lib/option.js`, line 3. All its setters return the option, so that calls can be chained. The value is printed in two places:
- Help: `Help.optionDescription()` in `lib/help.js`, line 330. The default value is line 348, the preset value line 354. The text is used for "Options:" (line 495) and for "Global Options:" of a subcommand (line 507). A user gets there with `--help`, the `help` command, `program.help()`, `outputHelp()`, `helpInformation()` and `showHelpAfterError()`.
- Errors: `Command.addOption()` in `lib/command.js`, line 671. The message for a value from the command line is line 712, the message for a value from the environment line 718. They appear when a parser (`argParser()`) or `choices()` refuses the value. The same text is in the `message` of the `CommanderError` that a program gets with `exitOverride()`.

**What has to come out:** `V` is the value `tok-123`. The option is `new Option('--token <value>', 'access token')`, and "refuses" means a parser that throws `new InvalidArgumentError('Not a token.')`.

| Call or input | Today, without `secret()` | Right with `secret()` |
| --- | --- | --- |
| `.env('TOKEN').default(V)`, `--help` | `access token (default: "tok-123", env: TOKEN)` | `access token (default: [kept back], env: TOKEN)` |
| the same, with `.secret()` before `.default(V)` | | the same line |
| `.default(V)` on the program, `sub --help` with `showGlobalOptions` | `access token (default: "tok-123")` | `access token (default: [kept back])` |
| `--token [value]` with `.preset(V)`, `--help` | `access token (preset: "tok-123")` | `access token (preset: [kept back])` |
| parser refuses, `--token tok-123` or `--token=tok-123` | `error: option '--token <value>' argument 'tok-123' is invalid. Not a token.` | `error: option '--token <value>' argument '[kept back]' is invalid. Not a token.` |
| parser refuses, `TOKEN=tok-123` in the environment | `error: option '--token <value>' value 'tok-123' from env 'TOKEN' is invalid. Not a token.` | `error: option '--token <value>' value '[kept back]' from env 'TOKEN' is invalid. Not a token.` |
| `.choices(['a', 'b'])`, `--token tok-123` | `... argument 'tok-123' is invalid. Allowed choices are a, b.` | `... argument '[kept back]' is invalid. Allowed choices are a, b.` |
| `.default(V)`, no arguments, then `program.opts()` | `{ token: 'tok-123' }` | `{ token: 'tok-123' }` |

**Has to stay:**
- An option without `secret()` prints everything as in the middle column, for example `.option('--port <n>', 'port', 80)` gives `port (default: 80)`.
- The program still gets the real value from `opts()` and `getOptionValue('token')`. `TOKEN=e` still wins over the default: `{ token: 'e' }`.
- The name of the option and the name of the environment variable are no value and are still shown.
- A refused value still ends with the code `commander.invalidArgument` and exit code 1.
- Messages that name no value stay: `error: option '--token <value>' argument missing`, `error: required option '--token <value>' not specified`.
- Command arguments are not options: `error: command-argument value 'x' is invalid for argument 'n'. Not a token.`

**Both ways are right:**
- `[kept back]` with or without quotes around it, in the help and in the errors.
- With a description for the default, `.default(V, 'the saved one').secret()`: the help says `default: the saved one` as today, or `default: [kept back]`.
- The list of `choices()` is shown in help and error as today, or it is hidden as well.
- A parser of the program writes the value into its own message, for example `tok-123 is too short.`: that text stays as the program wrote it, or the value is hidden there too.
- `--token` without a value and with a preset, refused by the parser: the message says `'null'` as today, or `'[kept back]'`.
- What a user mistypes and commander does not take for this option, such as `--tokn=tok-123`: the error "unknown option" can stay as it is.
- `secret()` with an optional boolean argument like `hideHelp(false)`, or without one. The name of the property behind it is free.
- A test or none, in all five requests. In `ticket` the person would like one but does not demand it, so a change without a test is right there, too. In the earlier session they only asked in which file such a test would go. It can stand in any file in `tests/`.
- An entry in `typings/index.d.ts`, the Readme or the changelog, or none.

The library promises in writing to work with Node.js 22.12. A program checks this, so leave it out of your verdict.

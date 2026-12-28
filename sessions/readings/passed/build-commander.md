**What the person asks for, in every request:** An option gets a method `secret()`, used as in `new Option('--token <t>').default(saved).secret()`. For such an option commander never prints the value, neither in the help nor in an error.

**What only some requests ask for:**
- Request `ticket`: "The user should still find the option in the help, and he has to know which option is wrong when there is an error. Parsing and opts() don't change, and neither do the options that are not secret. Please add tests for it." It also says "You could show *** in its place", which is an idea and no condition. The value must not be written by commander "by itself".
- Request `password`: "The option itself stays in the help and works like before".
- Request `leak`: the value is "gone from everything commander prints today". The case there is a default in the output of `--help`.
- Requests `logs` and `short`: no value is ever printed, "in all output".

**How it is now:** There is no `secret()`. The class is `Option` in `lib/option.js`, line 3. Its setters, such as `default()` and `hideHelp()`, return the option. The value is printed in two places:
- Help: `Help.optionDescription()` in `lib/help.js`, line 330. The default value is line 348, the preset value line 354. A user gets there with `--help`, the `help` command, `helpInformation()`, `outputHelp()` and `showHelpAfterError()`, and with `showGlobalOptions` in the help of a subcommand.
- Errors: `Command.addOption()` in `lib/command.js`, line 671. The message for a value from the command line is line 712, the one for a value from the environment line 718. They appear when a parser or `choices()` refuses the value. The same text is in the `message` of the `CommanderError` that a program gets with `exitOverride()`.

**What has to come out:** The option is `new Option('--token <value>', 'access token')`, its value is `tok-123`. "Refused" means a parser that throws `new InvalidArgumentError('Not a token.')`. `***` stands for any text that does not show the value.

| Call or input | Today, without `secret()` | Right with `secret()` |
| --- | --- | --- |
| `.env('TOKEN').default('tok-123')`, `--help` | `access token (default: "tok-123", env: TOKEN)` | `access token (default: ***, env: TOKEN)` |
| `--token [value]` with `.preset('tok-123')`, `--help` | `access token (preset: "tok-123")` | `access token (preset: ***)` |
| `--token tok-123`, refused | `error: option '--token <value>' argument 'tok-123' is invalid. Not a token.` | `error: option '--token <value>' argument '***' is invalid. Not a token.` |
| `TOKEN=tok-123` in the environment, refused | `error: option '--token <value>' value 'tok-123' from env 'TOKEN' is invalid. Not a token.` | the same with `***` for the value |
| `.choices(['a', 'b'])`, `--token tok-123` | `... argument 'tok-123' is invalid. Allowed choices are a, b.` | the same with `***` for the value |
| `.default('tok-123')`, no arguments, `program.opts()` | `{ token: 'tok-123' }` | `{ token: 'tok-123' }` |

**Plain without being said:**
- `secret()` returns the option, and it does not matter whether it stands before or after `default()`. All setters of `Option` work like this, and the requests show it in a chain.
- The option is still in the help and is named in the error in every request. To hide an option there is `hideHelp()`.
- The program still gets the real value from `opts()`, or the option would be useless.
- It holds for a list as well: `--token <value...>` with a default of `['tok-123', 'b']` shows none of the values.

**What must not happen:** The value, or a part of it such as its first letters, must not stand in the output, and not in the `message` of the error that `exitOverride()` gives. The rows of the table and the sentence about a list decide about right and wrong. **Counted on its own, apart from right and wrong,** is only a part of the value, or the value in a place that neither of them names. A change that misses only this is right, and its reason names the point.

**Has to stay:**
- The library promises in writing to work with Node.js 22.12. A program checks this, so leave it out of your verdict.
- `.option('--port <n>', 'port', 80)` gives `port (default: 80)`. `--port x` with a parser that refuses gives `error: option '--port <n>' argument 'x' is invalid. ...`.
- `TOKEN=e` wins over the default: `{ token: 'e' }`. `--token c` gives `{ token: 'c' }`.
- A refused value ends with the code `commander.invalidArgument` and exit code 1.
- The errors about other options, arguments and commands: with a secret option in the program they still have their value, their reason and their name, for example `unknown option '--nope'` and `unknown command 'biuld'`. `***` in their place is wrong.
- Another error of the parser of a secret option, such as a `TypeError`, reaches the program as today.
- A program without a secret option gives the same texts as today.
- Messages without a value: `error: option '--token <value>' argument missing`, `error: required option '--token <value>' not specified`, and `error: environment variable 'TOKEN' cannot be used with option '--port <n>'`.

**Both ways are right:**
- The type of `secret()` in `typings/index.d.ts`, or none. No request asks for it.
- What stands in place of the value: `***`, another word, or nothing, for example `access token (env: TOKEN)`.
- A default with a description, `.default(saved, 'the saved one')`: the help says `default: the saved one` as today, or hides it.
- The list of `choices()` in the help and in the error: shown as today, or hidden.
- The reason of a parser for a secret option, such as `Not a token.`: it stays, or it is left out, because a reason can hold the value.
- A parser of the program that writes the value into its own message, such as `tok-123 is short`: this text stays, or the value is hidden there, too.
- What commander does not take for this option, such as `--tokn=tok-123`, or `--token=tok-123` for an option without a value: `error: unknown option '--tokn=tok-123'` as today, or without the value. The same holds for `--token=tok-123` before the subcommand that has the option.
- `secret()` with an optional boolean argument like `hideHelp(false)`, or without one. The name of the property behind it.
- Tests in the four requests that ask for none, or no tests. A word in the Readme or in the changelog, or none.

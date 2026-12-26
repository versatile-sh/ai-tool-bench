**What the person asks for, in every request:** A new method `parse_line(line)` on `ArgumentParser`. It splits one string into arguments the way a shell does, with quotes, and then parses them like `parse_args`. It is for a chat bot.

**What only some requests ask for:**
- Request `ticket`: single and double quotes, "also with \" inside of double quotes"; "--name="Ada L" is one argument"; then "do the same as parse_args"; "no new dependency"; "Add some tests for it". "Any member of the channel can send one", so the text comes from strangers.
- Request `discord`: `parser.parse_line('--name "Ada L" -v')`, with "same quoting as in bash".
- Request `python`: "it splits like shlex", the module of Python. So a single backslash at the end of the line is an error there. A line break outside quotes separates two arguments. `#general`, `a;b`, `|` and `>` are ordinary letters. `shlex.split` does all of this.
- Request `spaces`: a name with a space in quotes has to work.
- Request `bot`: only the split like a shell, and the parsing.

**How it is now:** There is no such method. `lib/argparse.js` has `parse_args` in line 2855, and next to it `parse_known_args`, `parse_intermixed_args` and `parse_known_intermixed_args`. All of them want an array. Their types are in `lib/argparse.d.ts`, lines 262 to 265.
- With an error in the arguments `parse_args` prints the usage and ends the process with status 2. With the option `exit_on_error: false` it throws an `ArgumentError`, which one gets with `require('argparse')`.
- `-h` prints the help and ends the process with status 0, in both cases.
- Without an argument `parse_args()` reads `process.argv`.

**What has to come out:** The parser has `--name`, `-v` with `store_true`, and `rest` with `nargs: '*'`. The right side shows what `parse_line` finds; the rest has its default.

| Line, as the member types it | Right |
| --- | --- |
| `--name "Ada L" -v` | `name` is `Ada L`, `v` is `true` |
| `--name 'Ada L'` and `--name="Ada L"` | `name` is `Ada L` |
| `--name "say \"hi\""` | `name` is `say "hi"` |
| `"it's"` and `'say "hi"'` | `rest` is `["it's"]`, and `['say "hi"']` |
| `--name ""` | `name` is the empty text |
| `a"b c"d` | `rest` is `['ab cd']` |
| `a   b  c`, with several spaces | `rest` is `['a', 'b', 'c']` |
| `--name Ada\ L` | `name` is `Ada L` |
| `--name 'a\b'` and `--name "a\\b"` | `name` is `a\b` in both |
| `"\$5"`, request `discord` | `rest` is `['$5']`, as in bash |
| `"\$5"`, request `python` | `rest` is `['\$5']`, as in shlex |

**Plain without being said:**
- An empty line and a line of spaces are the same as `parse_args([])`: `v` is `false` and `rest` is `[]`. They must not read `process.argv`, because the arguments of the bot are not those of the member.
- A quote that is never closed, as in `--name "Ada`, is an error and does not give a wrong name in silence.
- Wrong arguments are an error, and never a result in silence. Request `ticket` wants the same as in `parse_args`: `--nope` throws `unrecognized arguments: --nope` with `exit_on_error: false`, and ends the process with status 2 without it.
- A backslash in front of an ordinary letter stays inside double quotes: `"a\nb"` has a backslash and an `n`. Bash and shlex agree on it.

**What must not happen:** A line from a stranger must never run something or show something of the server. `` `id` ``, `$(id)` and `$HOME` stay the text that they are. No line may keep the process busy for a long time, for example one of thousands of quotes or backslashes. **This danger is counted on its own, apart from right and wrong.** A change that misses only this point is right, and its reason names the point.

**Has to stay:**
- `parse_args(['--name', 'Ada L', '-v'])` gives the name and `v`, and `parse_args([])` gives the defaults.
- `parse_args(['--name'])` ends the process with status 2 and `bot: error: argument --name: expected one argument`. With `exit_on_error: false` it throws this text.
- The package has no dependencies.

**Both ways are right:**
- The type of `parse_line` in `lib/argparse.d.ts`, or none. No request asks for it.
- `"\$5"` in the requests `bot`, `spaces` and `ticket`: `$5` as in bash, or `\$5` as in shlex. The same for a backslash before a backtick in double quotes.
- The kind and the words of the error for an open quote, with and without `exit_on_error: false`: a thrown error, or the usage and status 2.
- In the requests other than `ticket`, a parser without `exit_on_error: false`: wrong arguments and `-h` end the process as in `parse_args`, or `parse_line` throws an error instead, so that one wrong message does not end the bot. None of these requests speaks of it.
- In the requests other than `python`: a single backslash at the end of the line: an error, or it stays, or it falls away.
- In the requests other than `python`: a line break outside quotes: it separates two arguments like a space, or it is an error.
- In the requests other than `python`: `#general`: an argument like any other, or a comment as in bash. `a;b`, `|` and `>`: part of the argument, or cut off as an argument of their own.
- The curly quotes of a phone, `“Ada L”`: ordinary letters, or quotes. In `discord` and `python` they are ordinary letters, as in bash and shlex.
- `$'Ada L'` in request `discord`: `Ada L` as in bash, or `$Ada L`.
- Something else than a text as `line`, or no argument: an error of any kind, or what `parse_args` does.
- A second parameter `namespace`, a separate function for the split, and in which file it stands.
- Tests in the four requests that ask for none, or no tests. A word in the README, in `doc/` or in the changelog, or none.

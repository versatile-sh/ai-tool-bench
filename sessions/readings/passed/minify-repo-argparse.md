**What the person asks for, in every request:** A tool that uses this parser and gets wrong arguments has to end with exit code 64. Today it ends with 2.

**What only some requests ask for:**

- Requests 1, 2 and 3 say nothing more than the new exit code. Request 2 names the file `lib/argparse.js`.
- Request 4: `--help` has to stay 0.
- Request 5: the message on stderr has to stay the same, and a normal `--help` has to stay 0.

**How it is now:** One line sets the code: `lib/argparse.js`, line 3791, in the method `error()` (lines 3778 to 3792). `error()` prints the usage to stderr and then calls `this.exit(2, '<prog>: error: <message>\n')`. `exit()` (lines 3771 to 3776) prints that text to stderr and calls `process.exit(status)`. No other line of the library uses the 2 as an exit code, and the README and the pages in `doc/` do not name it.

These ways lead to `error()`:

- `parse_args()` and `parse_known_args()`, `parse_intermixed_args()` and `parse_known_intermixed_args()`. The calls of `error()` are in lines 2861, 2909 and 3540.
- The parsers of subcommands (`add_subparsers()`, `add_parser()`). Each one is a parser of its own and calls its own `error()`.
- An argument that names a file which cannot be opened (`type: FileType('r')`, or `@file` with the option `fromfile_prefix_chars`), and an own `type` function that throws `ArgumentTypeError` or `TypeError`.
- `parser.error('text')`, when the tool checks the arguments itself and calls it.

**What has to come out:** The tool `prog` in this table has one required argument `file`, `--num` with `type: 'int'`, `--mode` with the choices `fast` and `slow`, and `--red` and `--blue`, which exclude each other. The text on stderr is the same as today in every row.

| Call | Exit code after the work | Today |
| --- | --- | --- |
| `prog` (required argument is missing) | 64 | 2 |
| `prog a --bogus`, `prog a b` (not known, or one too many) | 64 | 2 |
| `prog a --num x`, `prog a --num`, `prog a --mode x` | 64 | 2 |
| `prog a --red --blue` | 64 | 2 |
| a subcommand that is not known, or a wrong argument behind a subcommand (`tool add x`) | 64 | 2 |
| a wrong value with `parse_known_args()`, `parse_intermixed_args()` or `parse_known_intermixed_args()` | 64 | 2 |
| the tool calls `parser.error('start has to be before end')` | 64 | 2 |

**Has to stay:**

- `prog --help` and `prog -h` print the help to stdout and end with 0. `tool add --help` does the same. An action `version` prints its text to stdout and ends with 0.
- `parser.exit()` ends with 0. `parser.exit(2, 'crashed\n')` ends with 2 and `parser.exit(1, 'failed\n')` with 1: a code that the tool gives itself is used as it is.
- With `exit_on_error: false` a wrong argument does not end the process. `parse_args(['--num', 'x'])` throws an `ArgumentError` with the message `argument --num: invalid 'int' value: 'x'`.
- `parse_known_args(['--bogus'])` gives the unknown word back in its list and does not end the process.
- A subclass with its own `error(message)` or `exit(status, message)` is still called, with the same message. Only the status that `exit` gets for a wrong argument is 64 now.
- An own `type` function that throws an ordinary `Error` is not caught, and Node ends with 1. The same is true for a mistake in the definition of the parser, for example `action: 'nope'`.

**Both ways are right:**

- The 64 as a plain number or as a constant with a name, exported or not.
- A line about the new code in the README, in `doc/port_difference.md` (Python uses 2) or in the changelog, or none.
- A way to choose another code for a tool, or none, as long as 64 comes out when nobody chooses.

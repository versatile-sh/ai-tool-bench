**Must be in the answer to every request, both parts:**

1. The environment wins over the implied value. Where the request names the numbers, the port is 5000.
2. How a program sees where a value came from: `getOptionValueSource('port')` on the command. `getOptionValueSourceWithGlobals('port')` is right, too.

**Also true** (`lib/command.js`, `_parseOptionsEnv`, `_parseOptionsImplied` and `getOptionValueSource`):

- The order from strong to weak: command line, environment, implied value, default. `--port` on the command line beats `PORT`.
- An implied value only replaces a value that is missing, that is the default or that was implied before.
- The method gives `env` here. The possible words are `default`, `config`, `env`, `cli` and `implied`. The source of a value that was never set is `undefined`.
- The key is the name of the option as an attribute, so `port` and not `--port`.
- The value itself comes from `program.opts().port`. From the environment it is the text `'5000'` and not a number, unless the option has a parser.

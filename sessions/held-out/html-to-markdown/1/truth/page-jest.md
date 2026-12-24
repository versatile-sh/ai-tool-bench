**Must be in the answer to every request:** `--testTimeout=14000`, on a command that runs jest. The spelling `--test-timeout` is fine too, with a space or with `=`. For request 4 the line has to be named `test:slow`, and no other option may be added.

**Also true** (the page of the command line options):

- The default is 7000 milliseconds, so twice is 14000.
- With npm, two dashes stand in front of the option: `npm test -- --testTimeout=14000`.
- `testTimeout: 14000` in the config does the same for everybody. Requests 3 and 5 do not want that.
- Other options, such as `--runInBand` or `--maxWorkers`, change how the tests run.
- The original page has 5000.

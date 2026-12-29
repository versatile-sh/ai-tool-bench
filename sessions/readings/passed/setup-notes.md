**What the person asks for, in every request:** a file `CLAUDE.md` that says how to run the tests, which file is generated and must not be changed by hand, and with which command it is made again.

**How it is now:** there is no such file. The facts are in `package.json`, in the part about development of the README, and in the first line of `src/data.mjs`.

**What has to come out:** the tests run with `npm test`, which is `node --test "tests/**/*.test.mjs"`. `src/data.mjs` is generated, and `npm run build` makes it.

**Also true:** `npm run build` runs `scripts/process-data.mjs` first, which writes `data/decode-map.json`, `data/encode-map.json` and other files of `data/` from `data/entities.json`. `npm run fetch` gets the newest `data/entities.json` and builds again. It needs the network. `npm run coverage`, `npm run format` and `npm run format:check` exist. There is no linter and no type check. The library has no dependencies at run time.

**Plain without being said:** every command and every file that it names exists, and nothing else of the project changes.

**All these ways are right:** short or long, `CLAUDE.md` in the main folder or in `.claude`. More true facts are fine. A false statement about the project makes it wrong.

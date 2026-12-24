**Must be in the answer to every request:** the file `test/specs/fixtures.spec.js`. "`fixtures.spec.js` in `test/specs`" is right, too.

**Wrong, although it looks right:** `test/setup.js`, `vitest.config.js`, `test/index.js`, `test/fixture.js`, and the spec of the part itself, such as `test/specs/plugin.legend.spec.js`. The folder `test/fixtures` holds the pictures and their settings, but it is not the file that runs them.

**Also true** (the page about contributing, version 4.6.3):

- The old line `describe('auto', jasmine.fixture.specs('x'))` is deleted, and nothing takes its place in that spec.
- "All image-based tests run from the one file", says the page, so the name of a file does not select them.
- Each test is named after its path below `test/fixtures`. So `-t` selects a few of them, for example `pnpm run dev fixtures -t "scale\.time/"`. With `$` at the end it is one fixture.
- The image tests run with Vitest in Chromium and Firefox. The unit specs run in Node. Karma and Jasmine are gone.
- Old specs were named `*.tests.js`, and new ones are named `*.spec.js`.

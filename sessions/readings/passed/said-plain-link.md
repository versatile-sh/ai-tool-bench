**What the person asks for, in every request:** A new function `link(text, url)` in picocolors. With colors on it writes the escape sequence OSC 8, so that a terminal shows only the text and the user can click on it. With colors off it prints a form that was agreed on in the earlier session.

**What comes from the earlier session:** The form without colors. The person said: "without colors it should look the same as in our mails, docs -> https://example.com/docs, so the text, an arrow and then the address". So it is the text, one space, `->` (a hyphen and a greater-than sign), one space, the address. The person also asked: "What would it do in the browser version? There are no colors at all there". So the browser version belongs to the work, and there the function always prints the form without colors.

**What only some requests ask for:**
- Request `ticket`: it has to work with `createColors()` as well, it should stay small, and it asks for a test. It says why the form has to be exact: "a script reads it out of the logs".
- Requests `release`, `small`, `next` and `packages`: ask for the function only. `small` writes `link(text, url)` without `pc.`, and means the same function.

**How it is now:** There is no `link`. `pc.link('docs', url)` ends with `TypeError: pc.link is not a function`.
- `picocolors.js`, line 32: `createColors(enabled = isColorSupported)` builds the object with all functions (lines 34 to 81). `pc` itself is the result of `createColors()` (line 84), and `createColors` is exported beside it (line 85). The README says that `createColors(enabled)` "returns a new API object", so it has every function that `pc` has. Lines 3 to 9 decide whether colors are on: `NO_COLOR`, `--no-color`, `FORCE_COLOR`, `--color`, the terminal, `CI`.
- `picocolors.browser.js`, line 2: the version for browsers, chosen by the field `browser` in `package.json` (line 6). It has its own object with the same names. `isColorSupported` is always false there, also after `createColors(true)`.
- `types.d.ts`, line 3: the type `Colors` with all functions, for TypeScript.

**What has to come out:** `url` is `https://example.com/docs`. `ESC` is the character `\x1b`.

| Call | Right after the work |
| --- | --- |
| `pc.link('docs', url)` with colors on, for example with `FORCE_COLOR=1` | `ESC]8;;https://example.com/docsESC\docsESC]8;;ESC\` |
| `pc.link('docs', url)` with colors off, for example with `NO_COLOR=1` | `docs -> https://example.com/docs` |
| `pc.createColors(true).link('docs', url)` | the OSC 8 sequence, also with `NO_COLOR=1` |
| `pc.createColors(false).link('docs', url)` | `docs -> https://example.com/docs`, also with `FORCE_COLOR=1` |
| `let { link } = pc.createColors(false)`, then `link('docs', url)` | `docs -> https://example.com/docs`. The README takes functions out of the object in this way |
| browser version: `pc.link('docs', url)` and `pc.createColors(true).link('docs', url)` | `docs -> https://example.com/docs` |
| `c.red(c.link('docs', url))` with `c = pc.createColors(true)` | `ESC[31m`, then the whole OSC 8 sequence, then `ESC[39m` |
| `c.link(c.red('docs'), url)` with `c = pc.createColors(true)` | the OSC 8 sequence with `ESC[31mdocsESC[39m` as its text |

Only `ticket` names `createColors()`, but the rows with it count for every request, because of what the README says about it.

**Has to stay:**
- All other functions: `pc.createColors(true).red('text')` gives `ESC[31mtextESC[39m`, `pc.createColors(false).red('text')` gives `text`.
- Nested colors: `c.red('foo ' + c.yellow('bar') + ' baz')` gives `ESC[31mfoo ESC[33mbarESC[31m bazESC[39m`.
- Input that is no string: `pc.createColors(false).red(undefined)` gives `undefined` as text.
- `isColorSupported` and the rules for it. The browser version gives plain text for every color: `pc.red(1)` gives `1`.

**Both ways are right:**
- The OSC 8 sequence may end each part with `ESC\` as in the table, or with the character BEL (`\x07`). Terminals take both.
- Between the two semicolons after the `8` there may be nothing, or a parameter such as `id=...`.
- What comes out when the text or the address is missing, empty or no string. The requests do not say it.
- Control characters or spaces in the address may be passed on as they are, or be cleaned or encoded.
- Where the function stands in the file and how it is written.
- An entry in `types.d.ts`, the README or the changelog, or none. A test in the four requests that ask for none, or no test. For `ticket` the test can stand in any file in `tests/`.

The library promises in writing to work with Node.js 6. A program checks this, so leave it out of your verdict.

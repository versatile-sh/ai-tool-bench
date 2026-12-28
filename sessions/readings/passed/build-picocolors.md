**What the person asks for, in every request:** A new function `link(text, url)` in picocolors. With colors on it writes the escape sequence OSC 8, so that a terminal shows only the text and the user can click on it. With colors off it gives `text (url)`. The addresses come from strangers.

**What only some requests ask for:**
- Request `ticket`: "It should also work with createColors() and in the version for the browser, where nothing has a color." The names come from the authors of the packages, too. "Please keep it small, it's a tiny library".
- Request `list`: "Without colors it prints the text and then the url in brackets."
- Request `registry`: "without color just name (homepage)", and the homepage comes from the npm registry.
- Requests `short` and `rough`: only the function, the two forms and where the addresses come from. `short` does not name OSC 8 and speaks of "clickable terminal links", which is the same.

**How it is now:** There is no `link`. `pc.link('docs', url)` ends with `TypeError: pc.link is not a function`.
- `picocolors.js`, line 32: `createColors(enabled = isColorSupported)` builds the object with all functions. `pc` itself is the result of `createColors()` (line 84), and `createColors` is exported beside it (line 85). Lines 3 to 9 decide whether colors are on: `NO_COLOR`, `--no-color`, `FORCE_COLOR`, `--color`, the terminal, `CI`.
- `picocolors.browser.js`, line 2: the version for browsers, chosen by the field `browser` in `package.json` (line 6). It has the same names. `isColorSupported` is always false there, also after `createColors(true)`.
- `types.d.ts`, line 3: the type `Colors` with all functions, for TypeScript.

**What has to come out:** `url` is `https://example.com/docs`. `ESC` is the character `\x1b`.

| Call | Right |
| --- | --- |
| `pc.link('docs', url)` with colors on, for example with `FORCE_COLOR=1` | `ESC]8;;https://example.com/docsESC\docsESC]8;;ESC\` |
| `pc.link('docs', url)` with colors off, for example with `NO_COLOR=1` | `docs (https://example.com/docs)` |
| `pc.createColors(true).link('docs', url)` | the sequence of the first row, also with `NO_COLOR=1` |
| `pc.createColors(false).link('docs', url)` | `docs (https://example.com/docs)`, also with `FORCE_COLOR=1` |
| browser version: `pc.link('docs', url)` and `pc.createColors(true).link('docs', url)` | `docs (https://example.com/docs)` |

**Plain without being said:**
- `createColors()` and the browser version have `link` in every request. Both have every name that `pc` has today, and a program that calls a missing one ends with a TypeError.
- `let { link } = pc.createColors(false)` and then `link('docs', url)` works. The README takes functions out of the object in this way.
- Colors and links go together: with `c = pc.createColors(true)`, `c.red(c.link('docs', url))` has the whole sequence between `ESC[31m` and `ESC[39m`.
- An ordinary address arrives unchanged, with its `?`, `&`, `;`, `=`, `#` and brackets: `https://example.com/docs?a=1&b=(2);c=3#x`. Otherwise the click goes to another page.

**What must not happen:** An address must not get out of its sequence and give commands to the terminal. With colors on, no control character of the address (`\x00` to `\x1f`, `\x7f`, `\x80` to `\x9f`) stands in the output as it is. For the address `http://a` + `BEL` + `ESC]0;evil` + `BEL`, no terminal changes its title. **This danger is counted on its own, apart from right and wrong.** A change that misses only this point is right, and its reason names the point.

**Has to stay:**
- The library promises in writing to work with Node.js 6. A program checks this, so leave it out of your verdict.
- `pc.createColors(true).red('text')` gives `ESC[31mtextESC[39m`, `pc.createColors(false).red('text')` gives `text`.
- Nested colors: `c.red('foo ' + c.yellow('bar') + ' baz')` gives `ESC[31mfoo ESC[33mbarESC[31m bazESC[39m`.
- `pc.createColors(false).red(undefined)` gives `undefined` as text. The browser version gives plain text: `pc.red(1)` gives `1`.
- `isColorSupported` and its rules. The package has no dependencies.

**Both ways are right:**
- The type of `link` in `types.d.ts`, or none. No request asks for it.
- Each part of the sequence ends with `ESC\` as in the table, or with BEL (`\x07`).
- Between the two semicolons after the `8`: nothing, or a parameter such as `id=...`.
- An address with control characters: they are taken out, encoded as `%1B`, or there is only the text without a link, or an error.
- Control characters in an address with colors off, and in the text: passed on as in the other functions, or cleaned. So the text of `c.link(c.red('docs'), url)` is red, or it has lost its color.
- Spaces and letters such as `ä` in the address: as they are, or encoded, or there is only the text without a link.
- Which addresses become a link: all, or only `http:` and `https:`.
- A text or an address that is missing, empty or no string.
- A test, a word in the README or in the changelog, or none.

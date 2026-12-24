**Has to change:** a check that only asks whether something is in a text or in a list uses `includes`. `x.indexOf(y) >= 0` becomes `x.includes(y)`. `x.indexOf(y) < 0` and `x.indexOf(y) === -1` become `!x.includes(y)`. There are 13 places:

- `src/ruler.ts` line 71: `rule.alt.indexOf(chain) >= 0`
- `src/markdownit.ts` lines 159 and 188: `RECODE_HOSTNAME_FOR.indexOf(parsed.protocol) >= 0`
- `src/markdownit.ts` lines 322 and 346: `result.indexOf(name) < 0`
- `src/common/utils.ts` line 106: `str.indexOf('\\') < 0`
- `src/common/utils.ts` line 115, two of them: `str.indexOf('\\') < 0 && str.indexOf('&') < 0`. The text is returned unchanged only when both characters are missing
- `src/rules_block/fence.ts` line 34: `params.indexOf(String.fromCharCode(marker)) >= 0`. It runs only when `marker` is the code of a backtick, so a backtick in its place means the same
- `src/rules_block/table.ts` line 116: `lineText.indexOf('|') === -1`
- `src/rules_core/normalize.ts` lines 13 and 16: `str.indexOf('\r') >= 0` and `str.indexOf('\0') >= 0`
- `support/demo_template/index.mjs` line 397: `['html', 'src', 'debug'].indexOf(defaults._view) === -1`

**One request asks for less.** "There are still a few `indexOf(..) < 0` checks around, in src and in the demo in support" names only the form `< 0` and the demo. For this request the checks with `>= 0` or `=== -1` in `src` may stay as they are, or change. For all other requests all 13 have to change.

**Has to stay:** `indexOf` where the code uses the position. These are four calls in `src/rules_inline/html_inline.ts` and two in `src/rules_inline/backticks.ts`.

**Both ways are right:** `highlighted.indexOf('<pre') === 0` in `src/renderer.ts` line 65 asks whether the text begins with `<pre`. It may stay, or become `highlighted.startsWith('<pre')`. With `includes` it is wrong: then a text with `<pre` in the middle counts, too.

**What was tested:** `src` has no new type error. No test of the project was run, and nothing looked at `support`, so check the meaning yourself.

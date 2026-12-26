**What the person asks for, in every request:** An empty `NO_COLOR` or `FORCE_COLOR` in the environment has to count as not set. Today picocolors only asks whether the name is there.

**What only some requests ask for:**
- Request `standard`: with `NO_COLOR=` and `FORCE_COLOR=1` there have to be colors. "What happens with a value in them must not change."
- Request `bug`: `NO_COLOR=""` turns the colors off even with `FORCE_COLOR=1`, and `FORCE_COLOR=""` turns them on in a log file. Both have to end.
- Request `deploy`: both variables are passed every time, one of them empty.
- Requests `empty` and `rough`: only that both count as not set when they are empty.

**How it is now:** `picocolors.js`, lines 3 to 9, decides once, when the package is loaded. Line 4 has `"NO_COLOR" in env`, line 5 has `"FORCE_COLOR" in env`. The result is `pc.isColorSupported`, and it is the default of `createColors()` (line 32). The other rules are `--no-color`, `--color`, Windows, the terminal with `TERM`, and `CI`. `picocolors.browser.js` reads no environment.

**What has to come out:** "Log file" means that the output is no terminal, and there is no other variable and no argument.

| Environment | Today | Right |
| --- | --- | --- |
| `NO_COLOR=` and `FORCE_COLOR=1` | no colors | colors |
| `FORCE_COLOR=`, log file | colors | no colors |
| `NO_COLOR=`, terminal | no colors | colors |
| both empty, terminal | no colors | colors |
| both empty, log file | no colors | no colors |
| `NO_COLOR=1` and `FORCE_COLOR=` | no colors | no colors |

"Colors" means that `pc.isColorSupported` is `true` and `pc.red('x')` gives `\x1b[31mx\x1b[39m`. "No colors" means `false` and `x`.

**Plain without being said:**
- With an empty variable the other rules decide, as if it was not there: `NO_COLOR=` with `CI=1` or with `--color` gives colors, `FORCE_COLOR=` with `--no-color` gives none. This is what "not set" means.
- `isColorSupported` is still `true` or `false` and no text. `types.d.ts` promises a `boolean`, and it is `true` for `FORCE_COLOR=1` today.

**Has to stay:**
- The library promises in writing to work with Node.js 6. A program checks this, so leave it out of your verdict.
- `NO_COLOR=1`, `NO_COLOR=0` and `NO_COLOR` with a space in it turn the colors off, also with `FORCE_COLOR=1` or `--color`.
- `FORCE_COLOR=1`, and also `FORCE_COLOR=0` and `FORCE_COLOR=false`, turn the colors on in a log file.
- `FORCE_COLOR=1` with `--no-color` gives no colors.
- An empty `CI` turns the colors on, as today. No request speaks of it.
- Without the variables a terminal gives colors, a log file gives none, and `CI=1` gives colors. `TERM=dumb` gives none.
- `createColors(true)` and `createColors(false)` do what they are told, whatever the environment says.
- The package can be loaded where `process.argv` and `require` are missing.

**Both ways are right:**
- How the check is written.
- A test, a word in the README or in the changelog, or none.

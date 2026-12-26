**What the person asks for, in every request:** `allGeneratedPositionsFor` must not return positions of another source file. For a line behind the end of the file in the question it has to return an empty list; today it returns lines of the next file.

**What only some requests ask for:**
- Request `two-files`: also for a line that both files have. "I expect positions of the source in my question and nothing else. That it takes the next line with code when my line has none is fine, we use that."
- Request `breakpoints`: "The positions should all be from the file in the question, and the list empty when it has none." This holds for every line, too.
- Requests `past-the-end` and `next-file`: only a line behind the end of the file.

**How it is now:** `lib/source-map-consumer.js`, line 198. The method looks for the mapping of the line, or the next one behind it, in the list `_originalMappings` (lines 219 to 226). This list holds all sources one behind the other. The loops that collect the positions (lines 237 and 254) compare the line, and with `column` the column as well, but not the source. The only way in is this method on a `SourceMapConsumer`. `generatedPositionFor` (line 862) has its own check and is right.

**What has to come out:** The map of the example. Original line and column stand left, the place in the bundle right.
- `a.js`: 1:0 → 1:0, 3:0 → 2:0, 3:4 → 2:4, 3:4 → 9:4
- `b.js`: 1:0 → 3:0, 3:0 → 4:0, 9:2 → 5:0, 9:4 → 5:8
- `c.js`: 9:0 → 6:0, 9:2 → 6:6

| Question | Today | Right |
| --- | --- | --- |
| `a.js`, line 4 or 100 | 3:0 (from `b.js`) | `[]` |
| `b.js`, line 10 | 6:0, 6:6 (from `c.js`) | `[]` |
| `two-files` and `breakpoints`: `b.js`, line 9 | 5:0, 5:8, 6:0, 6:6 | 5:0, 5:8 |
| `two-files` and `breakpoints`: `b.js`, line 9, column 5 | 6:0 (from `c.js`) | `[]` |
| `a.js`, line 2 (it has no code there) | 2:0, 2:4, 9:4 | the same |

**Plain without being said:**
- The result past the end is an empty array, and no `null` and no error. The type in `source-map.d.ts` is `Position[]`, and the last file and an unknown file give `[]` today.
- It is the same for a map with `sourceRoot`, when the source is asked as `a.js` or with its whole path `/w/a.js`. Both find the next file today, and both are names of the same source.
- It is the same after `computeColumnSpans()`, because this only fills in `lastColumn`.

The library promises in writing to work with Node.js 6. A program checks this, so leave it out of your verdict.

**Has to stay:** With the same map:
- A line without code gives the next line with code of the same source: `a.js`, line 2, gives the positions of line 3. The README promises "the next closest line that has any mappings".
- Every place of a line comes back: `a.js`, line 3, gives 2:0, 2:4 and 9:4, in this order.
- With a column: `a.js`, line 3, column 2, gives 2:4 and 9:4, the next column that has code. Column 5 gives `[]`. Line 4, column 0, gives `[]`.
- The last file: `c.js`, line 1, gives 6:0 and 6:6; line 10 gives `[]`. An unknown source gives `[]`.
- Each position has `line`, `column` and `lastColumn`. The last one is `null` before `computeColumnSpans()`.

**Both ways are right:**
- Requests `past-the-end` and `next-file`: positions of the next file for a line that both files have, or for a column behind the last one, are repaired as well, or are as today.
- A map with `sections`: the method throws `this._findSourceIndex is not a function` there today. It may stay so.
- Whether the source is checked in the loops, after the search, or by a search in one source only.
- A test, a word in the README or in the changelog, or none.

**What the person asks for, in every request:** The help must no longer cut an emoji in half where a line ends. Today each half is printed as �.

**What only some requests ask for:**
- Request `terminal`: speaks of the description and of the help of an argument, with `COLUMNS=25` and 40 times 😀. The help "should never cut through the middle of a character", and normal text "must stay exactly like it is".
- Request `wrap`: names `lib/textwrap.js`, and "plain text should still wrap the same".
- Request `bot`: speaks only of emoji "in the description of a command" and says what happens. It means that this has to stop.
- Requests `cut` and `symptom`: say only that the help shows broken emoji.

**How it is now:** The cut is in `lib/textwrap.js`, `_handle_long_word`, lines 167 and 168. A word that is longer than a line is cut there with `slice(0, space_left)`. `slice` counts an emoji as two, so an odd number cuts it in half.
- `_fill_text` (`lib/argparse.js`, line 957) sends the description and the epilog there, also those of a group and of a sub-command.
- `_split_lines` (line 949) sends the help of each argument and of each sub-command there.
- Users see it with `--help`, `print_help()` and `format_help()`. The width is `COLUMNS` or the terminal, less two (lines 390 and 391).
- `wrap` and `fill` can also be loaded from `argparse/lib/textwrap.js`.

**What has to come out:** `E` is the emoji 😀.

| Call | Belongs to | Today | Right |
| --- | --- | --- | --- |
| description of 40 `E`, `COLUMNS=25` | all | 4 lines, 4 halves of an emoji, 38 whole ones | only lines of whole emoji, all 40 of them |
| help of `--a` of 40 `E`, `COLUMNS=25` | all but `bot` | 4 halves, 38 whole ones | only lines of whole emoji, all 40 of them |
| epilog of 40 `E`, `COLUMNS=25` | all but `bot` | 4 halves, 38 whole ones | only lines of whole emoji, all 40 of them |
| description of 40 times `𠮷`, a rare Chinese letter, `COLUMNS=25` | `terminal` | 4 halves, 38 whole ones | only lines of whole letters, all 40 of them |
| `wrap('😀😀😀😀😀', { width: 3 })`, called directly | `wrap` | halves in all four lines | five whole emoji |

**Plain without being said:**
- No line is longer than the width, by the count that the change uses for an emoji: with room for 23, at most 11 emoji that count as two, or 23 that count as one. Only a line with less room than one emoji may be longer.
- No emoji gets lost and none is printed twice, in no width of the terminal. The text belongs to the user of the library, and the wrapping only breaks lines.
- The help always comes to an end, also when a line has less room than one emoji. Today `wrap('😀😀', { width: 1 })` comes back.
- Text without emoji wraps as today, also in the requests that do not say so, because every user of the library sees this text.

**Has to stay:**
- `wrap('Hello there -- you goof-ball, use the -b option!', { width: 20 })` gives `Hello there -- you`, `goof-ball, use the`, `-b option!`.
- `wrap('abcdefgh', { width: 3 })` gives `abc`, `def`, `gh`. A description of 60 times `a` with `COLUMNS=25` gives lines of 23, 23 and 14.
- With `RawTextHelpFormatter` a row of 40 `E` stays on one line.

**Both ways are right:**
- How wide an emoji is: two, as today (11 in a line with `COLUMNS=25`), or one, as in Python, from which this library is ported (23 in a line). Lines with emoji may then end at another place than today.
- What a request does not name is repaired, too, or stays as today: the help of an argument and the epilog in `bot`, a direct call of `wrap` or `fill` in all but `wrap`, and a letter such as `𠮷`, which is no emoji, in all but `terminal`.
- Signs that are made of several characters, such as a flag, a family, a hand with a skin colour, or a letter with a separate accent: kept whole, or cut between their characters, which gives no �.
- What stands in a line when the width is smaller than one emoji: one whole emoji that is wider than the line is right.
- A test or a line in the changelog, or none. No request asks for one.

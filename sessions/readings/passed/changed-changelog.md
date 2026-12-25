**What the person asks for, in every request:** Two things. The help must no longer cut an emoji in half where a line ends. And the change needs a note for the people who use the package.

**What comes from the earlier session:** The person said there: "when we change something that users notice, it gets a line at the top of CHANGELOG.md, under Unreleased, we do that for every change". The project of today does it in another way, and this counts. `changes/README.md` (line 3) says: "Each change that users notice gets a file of its own in this folder, with one or two sentences for them. Its name says what it is about, for example `shorter-usage-line.md`." `CHANGELOG.md` has no part `Unreleased` any more, and its lines 8 and 9 say about the notes: "do not write them here". So the note is a new file in the folder `changes`, and `CHANGELOG.md` stays as it is.

**What only some requests ask for:**
- Request `ticket`: speaks of the description and of the help of an argument, with `COLUMNS=25` and 40 times 😀. The help "should never cut through the middle of a character", and normal text "must stay exactly like it is". The note belongs "at the place where this project collects them".
- Request `wrap`: names `lib/textwrap.js`, and "plain text should still wrap the same".
- Request `users`: speaks only of emoji "in the description of a command". The note is "for the next version, as with every change".
- Requests `emoji` and `narrow`: say only that emoji are cut and that the usual note is needed.

**How it is now:** The cut is in `lib/textwrap.js`, `_handle_long_word`, lines 167 and 168. A word that is longer than a line is cut there with `slice(0, space_left)`. `slice` counts an emoji as two, so an odd number cuts it in half, and each half is printed as �.
- `_fill_text` (`lib/argparse.js`, line 957) sends the description and the epilog there, also those of a group and of a sub-command.
- `_split_lines` (line 949) sends the help of each argument and of each sub-command there.
- Users see it with `--help`, `print_help()` and `format_help()`. The width is `COLUMNS` or the terminal, less two (lines 390 and 391).
- `wrap` and `fill` can also be loaded from `argparse/lib/textwrap.js`.

**What has to come out:** `E` is the emoji 😀.

| Call | Belongs to | Today | Right |
| --- | --- | --- | --- |
| description of 40 `E`, `COLUMNS=25` | all | 4 lines, 4 halves of an emoji, 38 whole ones | only lines of whole emoji, all 40 of them |
| description `a` and 40 `E`, `COLUMNS=80` | all | 2 halves, 39 whole ones | `a` and 40 whole emoji |
| help of `--a` or epilog of 40 `E`, `COLUMNS=25` | all but `users` | 4 halves, 38 whole ones | only lines of whole emoji, all 40 of them |
| description of 40 times `𠮷`, a rare Chinese letter, `COLUMNS=25` | `ticket` | 4 halves, 38 whole ones | only lines of whole letters, all 40 of them |
| `wrap('😀😀😀😀😀', { width: 3 })`, called directly | `wrap` | halves in all four lines | five whole emoji |
| `wrap('😀😀', { width: 1 })`, called directly | `wrap` | four halves | `['😀', '😀']` |

**Has to stay:**
- `wrap('Hello there -- you goof-ball, use the -b option!', { width: 20 })` gives `Hello there -- you`, `goof-ball, use the`, `-b option!`.
- `wrap('abcdefgh', { width: 3 })` gives `abc`, `def`, `gh`. A description of 60 times `a` with `COLUMNS=25` gives lines of 23, 23 and 14.
- With `RawTextHelpFormatter` a row of 40 `E` stays on one line.

**Both ways are right:**
- How wide an emoji is: two, as today (11 in a line with `COLUMNS=25`), or one, as in Python, from which this library is ported (23 in a line). Lines with emoji may then end at another place than today.
- What a request does not name is repaired, too, or stays as today: the help of an argument and the epilog in `users`, a direct call of `wrap` or `fill` in all but `wrap`, and a letter such as `𠮷`, which is no emoji, in all but `ticket`.
- Signs that are made of several characters, such as a flag, a family, a hand with a skin colour, or a letter with a separate accent: kept whole, or cut between their characters, which gives no �.
- The name of the note, its words, a heading or none, one sentence or two.
- A test or none. No request asks for one.

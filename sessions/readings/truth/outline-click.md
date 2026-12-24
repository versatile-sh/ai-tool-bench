**Must be in the answer to every request:** 62 characters.

**Also true** (`src/click/core.py`, `get_short_help_str`, and `src/click/utils.py`, `_make_default_short_help`):

- The three dots are part of the 62.
- The text is only cut between two words, so a shortened text is often shorter than 62.
- A text of 62 characters or fewer stays whole.
- Only the first sentence of the first paragraph counts.
- A text in `short_help` is not cut in the completion.
- In `--help` the width of the terminal decides, and not the 62.
- The original package has 45.

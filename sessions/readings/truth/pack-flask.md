**Must be in the answer to every request:** `" seq"`, with one space in front. Without the space it is another key, so an answer that has `seq` and nowhere the space is wrong. A space that only shows in the text of the answer, as in ` seq`, is enough.

**Also true** (`src/flask/json/tag.py`, `TagTuple`):

- The tuple `(1, 2)` becomes `{" seq": [1, 2]}`.
- Lists, numbers and strings stay as they are.
- Other types have other keys, also with a space in front: `" b"` for bytes, `" m"` for Markup, `" u"` for a UUID, `" d"` for a date, `" di"` for some dicts.
- The original package has `" t"`.

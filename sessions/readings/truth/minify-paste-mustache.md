**Must be in the answer to every request:** `&#x27;`

**Also true** (`mustache.js`, `entityMap`):

- `O'Brien` becomes `O&#x27;Brien`. A browser shows an apostrophe for it. Plain text shows the code.
- `&#39;` means the same character, but it is another text, so a test that compares the text fails.
- `{{{name}}}` and `{{&name}}` do not change the value. An own `escape` function is possible as well.
- The code also replaces `&`, `<`, `>`, `"`, `/`, the backtick and `=`.
- The original package writes `&#39;`.

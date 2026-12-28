**Must be in the answer to every request:** the expected HTML is `<p><s><a href="https://example.com/path">https://example.com/path</a></s> text</p>`, followed by a newline.

The `<s>` tags are the point.

**Wrong, although it looks right:** the same line with `<del>` in place of `<s>`. That is what most markdown libraries produce, but not what this fixture expects.

**Also true** (the fixtures):

- The case has `checkEditor` true.
- Without the space, `~~https://example.com/path~~text` expects `<p>~~<a href="https://example.com/path~~text">https://example.com/path~~text</a></p>`.
- The file has 32 cases.
- A remark that GitHub style renderers usually emit `<del>` is right, when `<s>` is given as the expected output.

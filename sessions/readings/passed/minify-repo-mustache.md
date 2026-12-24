**What the person asks for, in every request:** A slash in a value that a `{{ }}` tag prints has to come out as `/`. Today it comes out as `&#x2F;`. This has to be so without a new setting in the program.

**What only some requests ask for:**

- Requests 1 and 2 ask for the slash and say nothing about the other characters.
- Request 3: everything else has to be escaped as before.
- Request 4 asks only for the slash too. It names `mustache.js`, which is the name of the library and of its file.
- Request 5: the other characters have to be escaped exactly as today. The person wants to keep the two braces, because three braces escape nothing.

**How it is now:** `mustache.js`: the list `entityMap` (lines 60 to 69) has the slash in line 66. The function `escapeHtml()` (lines 71 to 75) looks for eight characters with the pattern in line 72 and replaces each one with its entry in the list. Line 757 gives this function to users as `Mustache.escape`. `escapedValue()` (lines 663 to 668) calls it for each tag that escapes.

These ways lead there:

- `Mustache.render()` and `new Mustache.Writer().render()`, with `{{name}}`, `{{a.b}}` or `{{.}}`. It is the same in sections, in partials, in the text that a function in a section renders, with other tags than `{{ }}`, and when the value is a function.
- `Mustache.escape()`, when a program calls it directly.
- The command `mustache view.json template.mustache` (`bin/mustache`).

`mustache.mjs` and `mustache.min.js` are built from `mustache.js` and are not part of the source.

**What has to come out:**

| Call | After the work | Today |
| --- | --- | --- |
| `Mustache.render('{{url}}', { url: 'https://example.com/a/b' })` | `https://example.com/a/b` | `https:&#x2F;&#x2F;example.com&#x2F;a&#x2F;b` |
| the same with `https://example.com/?a=1&b=2` | `https://example.com/?a&#x3D;1&amp;b&#x3D;2` | the same with `&#x2F;` for each slash |
| `{{v}}` with ``& < > " ' / ` =`` | `&amp; &lt; &gt; &quot; &#39; / &#x60; &#x3D;` | `&#x2F;` in the place of `/` |
| `{{company}}` with `<b>GitHub</b>` (the README, line 138, shows it like this) | `&lt;b&gt;GitHub&lt;/b&gt;` | `&lt;b&gt;GitHub&lt;&#x2F;b&gt;` |
| `{{v}}` with `x/y`, in every way of the first point above | `x/y` | `x&#x2F;y` |
| `Mustache.escape('a/b & <c>')` (requests 1, 4 and 5) | `a/b &amp; &lt;c&gt;` | `a&#x2F;b &amp; &lt;c&gt;` |

**Has to stay:**

- The seven other characters: ``& < > " ' ` =`` come out as `&amp; &lt; &gt; &quot; &#39; &#x60; &#x3D;`. So `{{v}}` with the text `a&#x2F;b` gives `a&amp;#x2F;b`.
- `{{{v}}}` and `{{&v}}` print the value as it is: `<a href="/x">&` stays `<a href="/x">&`.
- An own function counts: with `{ escape: (s) => '[' + s + ']' }` as the fourth argument, `{{v}}` with `a/b` gives `[a/b]`. A function that the program puts into `Mustache.escape` is used too.
- Numbers are printed as they are, and a value that is missing or `null` prints nothing.

**Both ways are right:**

- Requests 2 and 3 speak only of what a tag prints. For them `Mustache.escape('a/b')`, called directly, may give `a/b` or `a&#x2F;b`.
- A way to get `&#x2F;` back, or none, as long as `/` comes out when nobody asks for it.
- One expected text in the tests has the old output (`test/_files/escaped.txt`, line 2). It is changed along, or it is not.

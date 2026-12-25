**What the person asks for, in every request:** The error about a missing close tag has to say on which line of the template the tag stands that was not closed.

**What only some requests ask for:**

- Requests 1, 2 and 3 ask only for the line number. They do not say that the old words of the message have to stay. Request 2 names `ejs.js`; in this source it is `lib/esm/ejs.js`.
- Request 4: the old text has to stay, because they search for it in the logs. So `Could not find matching close tag for "<%="` stays in one piece.
- Request 5: the words of the message stay, and the number is only added.

**How it is now:** One place makes this error: `lib/esm/ejs.js`, line 759, in `generateSource()`. The check stands in lines 755 to 761. The error is thrown while the template is compiled, before anything runs. Its message is `Could not find matching close tag for "<%=".` with the signs of the tag and nothing else.

These ways lead there:

- `ejs.compile()`, `ejs.render()` and `new ejs.Template(text, options).compile()`, which throw it.
- `ejs.renderFile()` and `ejs.__express()`, which hand it to the callback, or reject the promise when there is no callback.
- `include()` inside a template, when the included file has the open tag.
- The command `ejs file.ejs`, which prints the message to stderr (`bin/cli.js`, line 260).

`lib/cjs/ejs.js`, `ejs.js` and `ejs.min.js` are built from `lib/esm/ejs.js` and are not part of the source.

**What has to come out:** The message names the line on which the open tag starts, and the first line is 1. Today no row has a number.

| Template | Line in the message |
| --- | --- |
| `'<p>\n<%= name\n</p>'`, with `compile`, `render`, `Template`, `renderFile` and the command line | 2 |
| `'<%= name'` | 1 |
| `'one\ntwo\n<%= a\n<%= b %>\n'`: the first tag is open, a later one is closed | 3 |
| `'<%\n var a = 1;\n%>\n<%= a'`: a closed tag over three lines stands before it | 4 |
| `'1\n2\n<%= a %> <%= b\n4'`: the second tag on the line is open | 3 |
| `'a\r\nb\r\n<%= c\r\nd'`: line ends from Windows | 3 |
| `<%`, `<%-`, `<%_` or `<%#` in place of `<%=`, and own signs, for example `'a\n<?= c'` with `{ delimiter: '?' }` | the line of that tag, here 2 |
| `page.ejs` includes the file of the first row in its line 4 | 2, the line in the included file. The part about `page.ejs:4` stands in front of it as today |

**Has to stay:**

- Templates without an open tag give the same text as before: `ejs.render('<p><%= a %></p>', { a: '<b>' })` gives `<p>&lt;b&gt;</p>`. `<%%` is no open tag: `ejs.render('a <%% b\n')` gives `a <% b\n`.
- Errors at run time show the same line as today. `ejs.render('one\n<%= missing.name %>\nthree')` throws a message that begins with `ejs:2`, shows the lines around it and ends with `missing is not defined`. With `compileDebug: false` it is only `missing is not defined`.
- A mistake in the code of a closed tag still gives the `SyntaxError` with `while compiling ejs`.

**Both ways are right:**

- How the number is written and where it stands: `on line 2`, `(line 2)`, a block like the one of errors at run time (`ejs:2` and the lines around it), or something like this. The full stop at the end may stay behind `"<%="` or move behind the number, also for requests 4 and 5. For every request but 4 the number may also stand between the old words.
- With `compileDebug: false` errors at run time have no line today. Here the message may name the line or leave it out. A number that is there has to be the right one, so 2 in the first row.
- With `rmWhitespace: true` the library removes empty lines before it counts, and errors at run time show the line in this shorter text today. The line in the file as it was written and the line in the shorter text are both right.
- The name of the file, the column or the lines around the tag may be there too.

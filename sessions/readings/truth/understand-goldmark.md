**Must be in the answer to every request, both parts:**

1. For the HTML tags: `html.WithUnsafe()`.
2. For the line breaks: `html.WithHardWraps()`.

**Also true** (`renderer/html/html.go`, `markdown.go`, `README.md`):

- Both are options of the HTML renderer, from the package `github.com/yuin/goldmark/renderer/html`. They go into `goldmark.New` inside `goldmark.WithRendererOptions(...)`, beside `goldmark.WithExtensions(...)`. An own renderer is not needed.
- Without `WithUnsafe`, goldmark writes the comment `<!-- raw HTML omitted -->` in place of the tags. This is on purpose, for text that strangers write.
- `WithUnsafe` also lets links through that can run code, such as `javascript:`. It does not clean anything. For text from strangers, the output has to be cleaned by another program.
- The text between two tags inside a line stays in both cases, only the tags go.
- Without `WithHardWraps`, a single new line stays a new line in the HTML, and the browser shows a space. Two spaces or a backslash at the end of the line give a `<br>` without any option.
- `html.WithXHTML()` changes `<br>` into `<br />`. It does not turn new lines into breaks.
- The extension GFM has no part in either of the two.

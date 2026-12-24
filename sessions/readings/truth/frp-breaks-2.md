**Must be in the answer to every request:** two functions.

1. `encode` in `pkg/metrics/text/text.go` calls `escapeHelp`. It is the only caller outside the tests.
2. `Registry.WritePrometheus` in `pkg/metrics/text/registry.go` calls `encode`.

An answer that leaves one of them out is wrong. An answer that also names a function as a caller that does not call it is wrong. A function one level further up, or a test, may be named as long as the answer says what it is.

**Also true:**

- The calls are in `text.go`, line 66, and `registry.go`, line 52.
- One level more: `Registry.Handler` calls `WritePrometheus` (line 60), and `client/service.go` uses that handler for the page with the numbers of `frpc` (line 215).
- `escapeHelp` is in line 140 and handles two characters: the backslash and the line break. Quotes in the values of labels are the work of `escapeLabelValue`, another function (line 118).
- No test calls `escapeHelp` by its name. `TestEscaping` in `text_test.go` calls `encode` (line 116). It may be named or left out.
- A second function with the name `encode` does not exist here; other places only have the word in a message or call `Encode` of another package.

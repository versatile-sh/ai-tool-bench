**Has to change, for every request:** the eight calls of `strings.Replace` that end in `-1` become `strings.ReplaceAll` with the same first three arguments. Three are in `ast/print.go`, two in `inline_test.go` and three in `parser/options_test.go`.

All requests ask for `strings.ReplaceAll` by its name. Another way to replace text, such as `strings.NewReplacer`, is not what they asked for.

**Has to stay:** two calls that end in `1`. They replace only the first match: `strings.Replace` in `commonmark_extensions_test.go` line 131, and `bytes.Replace` in `md/md_renderer.go` line 991.

**Both ways are right:**

- The three calls of `bytes.Replace` that end in `-1`, in `markdown_test.go` lines 45 and 46 and in `parser/heading.go` line 220. They may stay, or become `bytes.ReplaceAll`.
- One call inside the other, or the last result returned directly, when every text is still replaced by the same text.

**What was tested:** `go vet` and the tests of the project pass.

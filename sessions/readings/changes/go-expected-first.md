**Has to change, for every request:** in `internal/js_parser/ts_parser_test.go` the function `expectParseErrorTS` takes `(t, expected, contents)`. All 387 calls of it follow: `t`, then the expected message, then the source.

**Has to stay:**

- Every string, letter for letter. The sources are code with quotes, commas and brackets, and some messages go over several lines.
- Every call with its comment. No test case may get lost.
- The other functions, also those with a similar name, such as `expectParseErrorTSX`, `expectParseErrorTargetTS`, `expectParseErrorExperimentalDecoratorTS` and `expectParseErrorTSNoAmbiguousLessThan`. They keep the source before the message.
- The line inside the function that calls `expectParseErrorCommon(t, contents, expected, ...)`. That function keeps its order.

**Both ways are right:** the parameters can be written as `expected string, contents string` or as `expected, contents string`.

**Good to know:** both values are strings, so a call in the old order compiles. Then the source is compared with the message, and the test fails.

**What was tested:** `go vet` and the tests of `internal/js_parser` pass.
